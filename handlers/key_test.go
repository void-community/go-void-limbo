package handlers

import (
	"bytes"
	"errors"
	"slices"
	"testing"

	"github.com/Shonz1/go-void-limbo/auth"
	clientboundConfiguration "github.com/Shonz1/go-void-limbo/packets/clientbound/configuration"
	clientboundLogin "github.com/Shonz1/go-void-limbo/packets/clientbound/login"
	"github.com/Shonz1/go-void-limbo/packets/serverbound/login"
	"github.com/Shonz1/go-void-limbo/types"
)

// A client from 26.4 on has no encryption request to answer. What an encrypted
// server asks it for is its half of a key exchange.
func TestHandleLoginStartServerboundPacketAsksAVersionThatExchangesKeysForItsKey(t *testing.T) {
	client := &fakeClient{
		protocolVersion:   types.ProtocolVersions.MINECRAFT_26_4,
		phase:             types.PhaseLogin,
		encryptionEnabled: true,
		publicKey:         []byte("an exchange key"),
		exchangeSalt:      -42,
	}

	if err := HandleLoginStartServerboundPacket(client, &login.LoginStartServerboundPacket{Name: "Notch"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Nothing goes out beside it: what follows waits on the client's answer.
	if len(client.written) != 1 {
		t.Fatalf("expected 1 written packet, got %d", len(client.written))
	}

	key, ok := client.written[0].(*clientboundLogin.KeyClientboundPacket)
	if !ok {
		t.Fatalf("expected *login.KeyClientboundPacket, got %T", client.written[0])
	}

	if key.Salt != client.exchangeSalt || !bytes.Equal(key.PublicKey, client.publicKey) {
		t.Errorf("key packet carries salt %d and key %q, want the connection's own %d and %q", key.Salt, key.PublicKey, client.exchangeSalt, client.publicKey)
	}

	// The name is mixed into the keys, so the client has to be told the one
	// this end derives them with.
	if key.ServerId != auth.ExchangeServerName {
		t.Errorf("server id = %q, want %q", key.ServerId, auth.ExchangeServerName)
	}

	if !key.ShouldAuthenticate {
		t.Error("should authenticate = false, want the client to tell Mojang it joined")
	}

	if client.exchangeBegins != 1 {
		t.Errorf("began %d key exchanges, want one", client.exchangeBegins)
	}
}

// The version below it is asked the way every version before was.
func TestHandleLoginStartServerboundPacketAsksAVersionBeforeTheExchangeForItsSecret(t *testing.T) {
	client := &fakeClient{
		protocolVersion:   types.ProtocolVersions.MINECRAFT_26_3,
		phase:             types.PhaseLogin,
		encryptionEnabled: true,
		publicKey:         []byte("a public key"),
		verifyToken:       []byte{0x01, 0x02, 0x03, 0x04},
	}

	if err := HandleLoginStartServerboundPacket(client, &login.LoginStartServerboundPacket{Name: "Notch"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(client.written) != 1 {
		t.Fatalf("expected 1 written packet, got %d", len(client.written))
	}

	if _, ok := client.written[0].(*clientboundLogin.EncryptionRequestClientboundPacket); !ok {
		t.Fatalf("expected *login.EncryptionRequestClientboundPacket, got %T", client.written[0])
	}

	if client.exchangeBegins != 0 {
		t.Errorf("began %d key exchanges, want none on a version that has no packet for one", client.exchangeBegins)
	}
}

func TestHandleLoginStartServerboundPacketReportsAFailureToBeginTheKeyExchange(t *testing.T) {
	client := &fakeClient{
		protocolVersion:   types.ProtocolVersions.MINECRAFT_26_4,
		phase:             types.PhaseLogin,
		encryptionEnabled: true,
		beginExchangeErr:  errors.New("no exchange key"),
	}

	if err := HandleLoginStartServerboundPacket(client, &login.LoginStartServerboundPacket{Name: "Notch"}); err == nil {
		t.Error("error = nil, want the failure to begin the exchange passed back")
	}

	if len(client.written) != 0 {
		t.Errorf("wrote %d packets, want none after the exchange could not be begun", len(client.written))
	}
}

func TestHandleKeyServerboundPacketAuthenticatesAndTellsTheClientToEncrypt(t *testing.T) {
	claimed := types.GameProfile{Uuid: "00000000-0000-0000-0000-000000000001", Username: "Notch"}
	authenticated := types.GameProfile{Uuid: "069a79f4-44e9-4726-a5be-fca90e38aaf5", Username: "Notch"}

	client := &fakeClient{protocolVersion: types.ProtocolVersions.MINECRAFT_26_4, phase: types.PhaseLogin, profile: claimed, authenticated: authenticated}
	packet := &login.KeyServerboundPacket{PublicKey: []byte("the client's key"), Signature: bytes.Repeat([]byte{0x5A}, 32)}

	if err := HandleKeyServerboundPacket(client, packet); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(client.completedExchangeKeys) != 1 || !bytes.Equal(client.completedExchangeKeys[0], packet.PublicKey) || !bytes.Equal(client.completedExchangeSignatures[0], packet.Signature) {
		t.Fatalf("completed the exchange with %q and % x, want the two fields the packet carried", client.completedExchangeKeys, client.completedExchangeSignatures)
	}

	// A login that is only checked after the client has been told to go on is a
	// login that was not checked.
	if client.authenticateCalls != 1 || client.authenticateAfter != 0 {
		t.Errorf("asked the session server %d times after %d packets, want once before any reply", client.authenticateCalls, client.authenticateAfter)
	}

	if len(client.written) != 1 {
		t.Fatalf("expected 1 written packet, got %d", len(client.written))
	}

	apply, ok := client.written[0].(*clientboundLogin.ApplyOptionsClientboundPacket)
	if !ok {
		t.Fatalf("expected *login.ApplyOptionsClientboundPacket, got %T", client.written[0])
	}

	if apply.Options != clientboundLogin.ConnectionOptionEncryption {
		t.Errorf("options = %d, want encryption alone", apply.Options)
	}

	// The cipher waits on the client's acknowledgement: it is still reading in
	// the clear until it has read the packet above, and writing in the clear
	// until it has answered.
	if client.appliedEncryption != 0 {
		t.Errorf("applied encryption %d times, want it left for the acknowledgement", client.appliedEncryption)
	}

	// The profile is Mojang's from here, and is what the acknowledgement
	// finishes the login as.
	if client.Profile().String() != authenticated.String() {
		t.Errorf("kept profile = %s, want the authenticated %s", client.Profile(), authenticated)
	}
}

func TestHandleKeyServerboundPacketDisconnectsAClientMojangDoesNotVouchFor(t *testing.T) {
	claimed := types.GameProfile{Username: "Notch"}

	client := &fakeClient{
		protocolVersion: types.ProtocolVersions.MINECRAFT_26_4,
		phase:           types.PhaseLogin,
		profile:         claimed,
		authenticateErr: errors.New("no record of this login"),
	}

	if err := HandleKeyServerboundPacket(client, &login.KeyServerboundPacket{}); err == nil {
		t.Fatal("error = nil, want the failed authentication reported")
	}

	// The client is still reading in the clear, so it can be told why it is
	// being let go, and is told nothing else.
	if len(client.written) != 1 {
		t.Fatalf("expected 1 written packet, got %d", len(client.written))
	}

	if _, ok := client.written[0].(*clientboundLogin.DisconnectClientboundPacket); !ok {
		t.Fatalf("expected *login.DisconnectClientboundPacket, got %T", client.written[0])
	}

	if client.Profile().String() != claimed.String() {
		t.Errorf("kept profile = %s, want the claimed one left as it was", client.Profile())
	}
}

func TestHandleKeyServerboundPacketStopsWhereTheExchangeFails(t *testing.T) {
	client := &fakeClient{
		protocolVersion:     types.ProtocolVersions.MINECRAFT_26_4,
		phase:               types.PhaseLogin,
		completeExchangeErr: errors.New("the integrity digest is not the one the session keys produce"),
	}

	if err := HandleKeyServerboundPacket(client, &login.KeyServerboundPacket{}); err == nil {
		t.Error("error = nil, want the failed exchange passed back")
	}

	// A client whose digest does not match derived other keys than this end
	// did, or none: there is no login to ask Mojang about and nothing to tell
	// it to apply.
	if client.authenticateCalls != 0 {
		t.Errorf("asked the session server %d times, want a login abandoned before it is asked about", client.authenticateCalls)
	}

	if len(client.written) != 0 {
		t.Errorf("wrote %d packets, want none once the exchange has failed", len(client.written))
	}
}

func TestHandleOptionsAppliedServerboundPacketEncryptsAndWritesLoginSuccess(t *testing.T) {
	authenticated := types.GameProfile{Uuid: "069a79f4-44e9-4726-a5be-fca90e38aaf5", Username: "Notch"}

	client := &fakeClient{protocolVersion: types.ProtocolVersions.MINECRAFT_26_4, phase: types.PhaseLogin, profile: authenticated}

	if err := HandleOptionsAppliedServerboundPacket(client, &login.OptionsAppliedServerboundPacket{}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// The client encrypts everything after this packet and decrypts everything
	// it reads, so the cipher goes on before a byte is written back.
	if client.appliedEncryption != 1 || client.appliedEncryptionAfter != 0 {
		t.Errorf("applied encryption %d times after %d packets, want once before any reply", client.appliedEncryption, client.appliedEncryptionAfter)
	}

	// Mojang was asked when the key arrived, and is not asked again.
	if client.authenticateCalls != 0 {
		t.Errorf("asked the session server %d times, want a login already settled left alone", client.authenticateCalls)
	}

	if !slices.Equal(client.announcedThresholds, []int32{compressionThreshold}) || len(client.compressionThresholds) != 0 {
		t.Errorf("announced compression at %v and enabled it at %v, want it announced once and not enabled", client.announcedThresholds, client.compressionThresholds)
	}

	if len(client.written) != 1 {
		t.Fatalf("expected 1 written packet, got %d", len(client.written))
	}

	loginSuccess, ok := client.written[0].(*clientboundLogin.LoginSuccessClientboundPacket)
	if !ok {
		t.Fatalf("expected *login.LoginSuccessClientboundPacket, got %T", client.written[0])
	}

	if loginSuccess.Profile.String() != authenticated.String() {
		t.Errorf("login success profile = %s, want the authenticated %s", loginSuccess.Profile, authenticated)
	}

	// Compression is what starts with this packet's acknowledgement. The
	// cipher is on already, and is not asked for twice.
	if loginSuccess.Options != clientboundLogin.ConnectionOptionCompression {
		t.Errorf("login success options = %d, want compression alone", loginSuccess.Options)
	}
}

// An acknowledgement of an apply options packet that was never sent is the
// end of the login rather than the rest of it.
func TestHandleOptionsAppliedServerboundPacketStopsWhereEncryptionIsRefused(t *testing.T) {
	client := &fakeClient{
		protocolVersion:    types.ProtocolVersions.MINECRAFT_26_4,
		phase:              types.PhaseLogin,
		profile:            types.GameProfile{Username: "Notch"},
		applyEncryptionErr: errors.New("the login was never authenticated"),
	}

	if err := HandleOptionsAppliedServerboundPacket(client, &login.OptionsAppliedServerboundPacket{}); err == nil {
		t.Error("error = nil, want the refusal passed back")
	}

	if len(client.written) != 0 {
		t.Errorf("wrote %d packets, want no login finished on a connection that was not encrypted", len(client.written))
	}

	if len(client.announcedThresholds) != 0 {
		t.Errorf("announced compression at %v, want a refused login left alone", client.announcedThresholds)
	}
}

// A client that defers compression frames its acknowledgement the plain way
// and everything after it for the threshold, so the switch comes before
// anything of the configuration phase is written.
func TestHandleLoginAcknowledgedServerboundPacketAppliesTheCompressionThatWasDeferred(t *testing.T) {
	registries := []types.ClientboundPacket{
		clientboundConfiguration.NewRegistryDataClientboundPacket("minecraft:dimension_type", []byte{0x01}),
	}

	client := &fakeClient{protocolVersion: types.ProtocolVersions.MINECRAFT_26_4, phase: types.PhaseLogin, loginSucceeded: true, registryPackets: registries}

	if err := HandleLoginAcknowledgedServerboundPacket(client, &login.LoginAcknowledgedServerboundPacket{}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if client.appliedCompression != 1 || client.appliedCompressionAfter != 0 {
		t.Errorf("applied compression %d times after %d packets, want once before anything is written", client.appliedCompression, client.appliedCompressionAfter)
	}

	// The brand, the registries and the finish.
	if len(client.written) != len(registries)+2 {
		t.Fatalf("expected %d written packets, got %d", len(registries)+2, len(client.written))
	}
}

// A 26.4 client's debug screen cannot be opened on a server that never named
// its brand, so the brand is the first thing the configuration phase sends.
func TestHandleLoginAcknowledgedServerboundPacketNamesTheServerBrandToAVersionThatExpectsOne(t *testing.T) {
	registries := []types.ClientboundPacket{
		clientboundConfiguration.NewRegistryDataClientboundPacket("minecraft:dimension_type", []byte{0x01}),
	}

	client := &fakeClient{protocolVersion: types.ProtocolVersions.MINECRAFT_26_4, phase: types.PhaseLogin, loginSucceeded: true, registryPackets: registries}

	if err := HandleLoginAcknowledgedServerboundPacket(client, &login.LoginAcknowledgedServerboundPacket{}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(client.written) == 0 {
		t.Fatal("wrote nothing")
	}

	brand, ok := client.written[0].(*clientboundConfiguration.CustomPayloadClientboundPacket)
	if !ok {
		t.Fatalf("first packet is %T, want the brand", client.written[0])
	}

	if brand.Channel != clientboundConfiguration.BrandChannel {
		t.Errorf("channel = %q, want %q", brand.Channel, clientboundConfiguration.BrandChannel)
	}

	// The payload is the brand as a string: its length, then the text.
	if want := append([]byte{byte(len(serverBrand))}, serverBrand...); !bytes.Equal(brand.Data, want) {
		t.Errorf("payload = % x, want % x", brand.Data, want)
	}

	// It is a configuration packet, so it goes out once the phase has moved.
	if client.writePhases[0] != types.PhaseConfiguration {
		t.Errorf("the brand was written in phase %d, want configuration", client.writePhases[0])
	}
}

// The versions before it showed a missing brand as a word rather than
// crashing on it, and are sent what they always were.
func TestHandleLoginAcknowledgedServerboundPacketNamesNoBrandToAVersionThatDoesWithout(t *testing.T) {
	client := &fakeClient{protocolVersion: types.ProtocolVersions.MINECRAFT_26_3, phase: types.PhaseLogin, loginSucceeded: true}

	if err := HandleLoginAcknowledgedServerboundPacket(client, &login.LoginAcknowledgedServerboundPacket{}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for _, written := range client.written {
		if _, ok := written.(*clientboundConfiguration.CustomPayloadClientboundPacket); ok {
			t.Fatal("named a brand to 26.3, which has no id registered for the packet")
		}
	}
}

func TestHandleLoginAcknowledgedServerboundPacketAppliesNothingForAVersionThatSwitchedAlready(t *testing.T) {
	client := &fakeClient{protocolVersion: types.ProtocolVersions.MINECRAFT_26_3, phase: types.PhaseLogin, loginSucceeded: true}

	if err := HandleLoginAcknowledgedServerboundPacket(client, &login.LoginAcknowledgedServerboundPacket{}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if client.appliedCompression != 0 {
		t.Errorf("applied compression %d times, want none: a 26.3 client switched when it was told the threshold", client.appliedCompression)
	}
}

// A threshold that cannot be applied leaves the two ends framing differently,
// so the login stops there rather than going on into configuration.
func TestHandleLoginAcknowledgedServerboundPacketStopsWhereCompressionCannotBeApplied(t *testing.T) {
	client := &fakeClient{
		protocolVersion:     types.ProtocolVersions.MINECRAFT_26_4,
		phase:               types.PhaseLogin,
		loginSucceeded:      true,
		applyCompressionErr: errors.New("no compression threshold was announced"),
	}

	if err := HandleLoginAcknowledgedServerboundPacket(client, &login.LoginAcknowledgedServerboundPacket{}); err == nil {
		t.Error("error = nil, want the refusal passed back")
	}

	if client.Phase() != types.PhaseLogin {
		t.Errorf("phase = %d, want the login phase left as it was", client.Phase())
	}

	if len(client.written) != 0 {
		t.Errorf("wrote %d packets, want none", len(client.written))
	}
}

// The acknowledgement is the client's to send whenever it likes, and one sent
// in place of an answer to the encryption request or the key packet is a
// client trying to walk past the check. It is moved nowhere and sent nothing,
// on the version that exchanges keys and on the ones that do not.
func TestHandleLoginAcknowledgedServerboundPacketRefusesALoginThatNeverSucceeded(t *testing.T) {
	for _, version := range []types.ProtocolVersion{
		types.ProtocolVersions.MINECRAFT_26_4,
		types.ProtocolVersions.MINECRAFT_26_3,
		types.ProtocolVersions.MINECRAFT_1_20_2,
	} {
		t.Run(version.Names[0], func(t *testing.T) {
			client := &fakeClient{
				protocolVersion:   version,
				phase:             types.PhaseLogin,
				encryptionEnabled: true,
				profile:           types.GameProfile{Username: "Notch"},
				registryPackets: []types.ClientboundPacket{
					clientboundConfiguration.NewRegistryDataClientboundPacket("minecraft:dimension_type", []byte{0x01}),
				},
			}

			if err := HandleLoginAcknowledgedServerboundPacket(client, &login.LoginAcknowledgedServerboundPacket{}); err == nil {
				t.Error("error = nil, want an acknowledgement of nothing refused")
			}

			if client.Phase() != types.PhaseLogin {
				t.Errorf("phase = %d, want the login phase left as it was", client.Phase())
			}

			if len(client.written) != 0 {
				t.Errorf("wrote %d packets, want none to a client nobody vouched for", len(client.written))
			}

			if client.appliedCompression != 0 {
				t.Errorf("applied compression %d times, want none", client.appliedCompression)
			}
		})
	}
}

// A second login start is refused before it can touch the profile, which by
// then may be the one Mojang vouched for.
func TestHandleLoginStartServerboundPacketRefusesASecondLoginStart(t *testing.T) {
	client := &fakeClient{protocolVersion: types.ProtocolVersions.MINECRAFT_26_4, phase: types.PhaseLogin, encryptionEnabled: true, publicKey: []byte("key")}

	if err := HandleLoginStartServerboundPacket(client, &login.LoginStartServerboundPacket{Name: "Notch"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	written := len(client.written)

	if err := HandleLoginStartServerboundPacket(client, &login.LoginStartServerboundPacket{Name: "Herobrine"}); err == nil {
		t.Error("error = nil, want a second login start refused")
	}

	if client.Profile().Username != "Notch" {
		t.Errorf("profile is now %s, want the first claim left as it was", client.Profile())
	}

	if len(client.written) != written {
		t.Errorf("wrote %d more packets, want none", len(client.written)-written)
	}
}
