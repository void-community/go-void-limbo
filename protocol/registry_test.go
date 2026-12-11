package protocol

import (
	"bytes"
	"encoding/binary"
	clientboundCommon "github.com/Shonz1/go-void-limbo/packets/clientbound/common"
	clientboundConfiguration "github.com/Shonz1/go-void-limbo/packets/clientbound/configuration"
	clientboundLogin "github.com/Shonz1/go-void-limbo/packets/clientbound/login"
	clientboundPlay "github.com/Shonz1/go-void-limbo/packets/clientbound/play"
	serverboundCommon "github.com/Shonz1/go-void-limbo/packets/serverbound/common"
	"github.com/Shonz1/go-void-limbo/packets/serverbound/login"
	serverboundPlay "github.com/Shonz1/go-void-limbo/packets/serverbound/play"
	"github.com/Shonz1/go-void-limbo/streams"
	"github.com/Shonz1/go-void-limbo/types"
	"math"
	"reflect"
	"testing"
)

type fakeServerboundPacket struct{}

func (p *fakeServerboundPacket) String() string { return "fakeServerboundPacket" }

type fakeClientboundPacket struct{}

func decodeFake(ms *streams.MinecraftStream) (types.ServerboundPacket, error) {
	return &fakeServerboundPacket{}, nil
}

func handleFake(client types.Client, packet types.ServerboundPacket) error {
	return nil
}

var (
	fakeServerboundType = reflect.TypeOf(fakeServerboundPacket{})
	fakeClientboundType = reflect.TypeOf(fakeClientboundPacket{})
)

func TestRegisterAndGetServerbound(t *testing.T) {
	r := NewRegistry()
	r.RegisterServerbound(types.PhaseLogin, fakeServerboundType, decodeFake, handleFake)
	r.RegisterServerboundId(types.PhaseLogin, types.ProtocolVersions.MINECRAFT_26_2, fakeServerboundType, 0x00)

	packetType, ok := r.GetServerboundType(types.PhaseLogin, types.ProtocolVersions.MINECRAFT_26_2, 0x00)
	if !ok {
		t.Fatal("expected registered packet type, got none")
	}

	if packetType != fakeServerboundType {
		t.Errorf("expected %s, got %s", fakeServerboundType, packetType)
	}

	entry, ok := r.GetServerbound(types.PhaseLogin, packetType)
	if !ok {
		t.Fatal("expected registered entry, got none")
	}

	if entry.Decoder == nil {
		t.Error("expected registered decoder, got nil")
	}

	if entry.Handler == nil {
		t.Error("expected registered handler, got nil")
	}

	if _, ok := r.GetServerboundType(types.PhaseLogin, types.ProtocolVersions.MINECRAFT_26_2, 0x01); ok {
		t.Error("expected no entry for unregistered packet id")
	}

	if _, ok := r.GetServerboundType(types.PhaseLogin, types.ProtocolVersions.ZERO, 0x00); ok {
		t.Error("expected no entry for unregistered protocol version")
	}

	if _, ok := r.GetServerboundType(types.PhaseStatus, types.ProtocolVersions.MINECRAFT_26_2, 0x00); ok {
		t.Error("expected no entry for unregistered phase")
	}
}

// A packet is implemented once and given an id per version, so the two versions
// may number it differently and still reach the same decoder.
func TestServerboundIdsAreVersionedAndImplementationIsNot(t *testing.T) {
	r := NewRegistry()
	r.RegisterServerbound(types.PhasePlay, fakeServerboundType, decodeFake, handleFake)
	r.RegisterServerboundId(types.PhasePlay, types.ProtocolVersions.MINECRAFT_26_1, fakeServerboundType, 0x11)
	r.RegisterServerboundId(types.PhasePlay, types.ProtocolVersions.MINECRAFT_26_2, fakeServerboundType, 0x22)

	for _, test := range []struct {
		version  types.ProtocolVersion
		packetId types.PacketId
	}{
		{types.ProtocolVersions.MINECRAFT_26_1, 0x11},
		{types.ProtocolVersions.MINECRAFT_26_2, 0x22},
	} {
		packetType, ok := r.GetServerboundType(types.PhasePlay, test.version, test.packetId)
		if !ok {
			t.Fatalf("protocol %d: expected id %#x to resolve", test.version.ID, test.packetId)
		}

		if packetType != fakeServerboundType {
			t.Errorf("protocol %d: expected %s, got %s", test.version.ID, fakeServerboundType, packetType)
		}
	}

	// The id one version gives a packet means nothing on the other.
	if _, ok := r.GetServerboundType(types.PhasePlay, types.ProtocolVersions.MINECRAFT_26_1, 0x22); ok {
		t.Error("expected 26.2's id to mean nothing on 26.1")
	}
}

func TestGetClientboundIdReturnsMinusOneForUnregisteredProtocolVersion(t *testing.T) {
	r := NewRegistry()
	r.RegisterClientboundId(types.PhaseLogin, types.ProtocolVersions.MINECRAFT_26_2, fakeClientboundType, 0x00)

	id := r.GetClientboundId(types.PhaseLogin, fakeClientboundType, types.ProtocolVersions.ZERO)
	if id != -1 {
		t.Errorf("expected -1 for a registered phase+packet-type on an unregistered protocol version, got %d", id)
	}
}

func TestGetClientboundIdRoundTrip(t *testing.T) {
	r := NewRegistry()
	r.RegisterClientboundId(types.PhaseLogin, types.ProtocolVersions.MINECRAFT_26_2, fakeClientboundType, 0x05)

	id := r.GetClientboundId(types.PhaseLogin, fakeClientboundType, types.ProtocolVersions.MINECRAFT_26_2)
	if id != 0x05 {
		t.Errorf("expected 0x05, got %d", id)
	}

	if r.GetClientboundId(types.PhaseStatus, fakeClientboundType, types.ProtocolVersions.MINECRAFT_26_2) != -1 {
		t.Error("expected -1 for unregistered phase")
	}

	if r.GetClientboundId(types.PhaseLogin, fakeServerboundType, types.ProtocolVersions.MINECRAFT_26_2) != -1 {
		t.Error("expected -1 for unregistered packet type")
	}
}

// appendByte is a transformer that marks the body it was given, so that a test
// can tell how many steps a body was carried across and in what order.
func appendByte(marker byte) Transformer {
	return func(in *streams.MinecraftStream, out *streams.MinecraftStream) error {
		body, err := in.ReadRest()
		if err != nil {
			return err
		}

		return out.WriteBytes(append(body, marker))
	}
}

func TestUpgradeBodyRunsTheStepsFromTheClientVersionUp(t *testing.T) {
	r := NewRegistry()
	r.RegisterUpgrade(types.PhasePlay, types.ProtocolVersions.MINECRAFT_26_1, fakeServerboundType, appendByte('a'))

	body, err := r.UpgradeBody(types.PhasePlay, fakeServerboundType, types.ProtocolVersions.MINECRAFT_26_1, []byte{0x01})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !bytes.Equal(body, []byte{0x01, 'a'}) {
		t.Errorf("expected the 26.1 step to have run, got %v", body)
	}

	// A client already on the latest version has nothing to be carried across.
	body, err = r.UpgradeBody(types.PhasePlay, fakeServerboundType, types.ProtocolVersions.MINECRAFT_26_2, []byte{0x01})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !bytes.Equal(body, []byte{0x01}) {
		t.Errorf("expected the body to be left alone, got %v", body)
	}
}

func TestDowngradeBodyRunsTheStepsFromTheLatestDown(t *testing.T) {
	r := NewRegistry()
	r.RegisterDowngrade(types.PhasePlay, types.ProtocolVersions.MINECRAFT_26_2, fakeClientboundType, appendByte('z'))

	body, err := r.DowngradeBody(types.PhasePlay, fakeClientboundType, types.ProtocolVersions.MINECRAFT_26_1, []byte{0x01})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !bytes.Equal(body, []byte{0x01, 'z'}) {
		t.Errorf("expected the 26.2 step to have run, got %v", body)
	}

	body, err = r.DowngradeBody(types.PhasePlay, fakeClientboundType, types.ProtocolVersions.MINECRAFT_26_2, []byte{0x01})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !bytes.Equal(body, []byte{0x01}) {
		t.Errorf("expected the body to be left alone, got %v", body)
	}
}

// A packet with nothing registered for a step crosses it untouched, which is
// what all but a handful do.
func TestBodyWithNoTransformerCrossesUntouched(t *testing.T) {
	r := NewRegistry()

	body, err := r.DowngradeBody(types.PhasePlay, fakeClientboundType, types.ProtocolVersions.MINECRAFT_26_1, []byte{0x01, 0x02})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !bytes.Equal(body, []byte{0x01, 0x02}) {
		t.Errorf("expected the body to be left alone, got %v", body)
	}
}

// The handshake is read before the connection has said what it speaks, so the
// version it is read at is not on the chain and nothing is carried anywhere.
func TestUnsupportedVersionIsLeftAlone(t *testing.T) {
	r := NewRegistry()
	r.RegisterUpgrade(types.PhaseHandshake, types.ProtocolVersions.MINECRAFT_26_1, fakeServerboundType, appendByte('a'))

	body, err := r.UpgradeBody(types.PhaseHandshake, fakeServerboundType, types.ProtocolVersions.ZERO, []byte{0x01})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !bytes.Equal(body, []byte{0x01}) {
		t.Errorf("expected the body to be left alone, got %v", body)
	}
}

func TestEncodeClientboundPutsTheVersionsIdInFrontOfTheBody(t *testing.T) {
	registry := NewDefaultRegistry(nil)
	keepAlive := &clientboundCommon.KeepAliveClientboundPacket{Id: 1}

	latest, err := registry.EncodeClientbound(types.PhasePlay, types.ProtocolVersions.MINECRAFT_26_2, keepAlive)
	if err != nil {
		t.Fatalf("EncodeClientbound() error: %v", err)
	}

	older, err := registry.EncodeClientbound(types.PhasePlay, types.ProtocolVersions.MINECRAFT_1_20_2, keepAlive)
	if err != nil {
		t.Fatalf("EncodeClientbound() error: %v", err)
	}

	body := []byte{0, 0, 0, 0, 0, 0, 0, 1}

	for _, version := range []struct {
		version types.ProtocolVersion
		encoded []byte
	}{
		{types.ProtocolVersions.MINECRAFT_26_2, latest},
		{types.ProtocolVersions.MINECRAFT_1_20_2, older},
	} {
		wantId := registry.GetClientboundId(types.PhasePlay, reflect.TypeOf(clientboundCommon.KeepAliveClientboundPacket{}), version.version)
		want := append([]byte{byte(wantId)}, body...)

		if !bytes.Equal(version.encoded, want) {
			t.Errorf("protocol %d: encoded % x, want % x", version.version.ID, version.encoded, want)
		}
	}

	// The two versions number the keep alive differently, which is the whole
	// reason the id is resolved per version.
	if latest[0] == older[0] {
		t.Errorf("both versions encode the keep alive under id %#x, want the ids to differ", latest[0])
	}
}

func TestEncodeClientboundRefusesWhatTheVersionDoesNotCarry(t *testing.T) {
	registry := NewDefaultRegistry(nil)

	if _, err := registry.EncodeClientbound(types.PhasePlay, types.ProtocolVersions.MINECRAFT_26_2, nil); err == nil {
		t.Error("EncodeClientbound(nil) succeeded, want an error")
	}

	// A configuration packet has no id in the play phase.
	packet := clientboundConfiguration.NewRegistryDataClientboundPacket("minecraft:dimension_type", []byte{1})
	if _, err := registry.EncodeClientbound(types.PhasePlay, types.ProtocolVersions.MINECRAFT_26_2, packet); err == nil {
		t.Error("EncodeClientbound() of a configuration packet in play succeeded, want an error")
	}
}

// registryCodecs is the one thing a default registry is built from beyond
// its tables: what a play login before 1.20.2 carries the registries as,
// each version's own.
type registryCodecs map[types.ProtocolId][]byte

func (r registryCodecs) RegistryCodecFor(version types.ProtocolVersion) []byte {
	return r[version.ID]
}

// dimensionTypes stands in for the dimension type a play login before 1.19
// spells out, which comes from the same source as the registries and only
// for those versions, each's own.
var dimensionTypes = map[types.ProtocolId][]byte{
	// 1.16.1's is a name rather than an entry, as the string it is written as.
	types.ProtocolVersions.MINECRAFT_1_16_1.ID: {0x07, 'o', 'l', 'd', ':', 'd', 'i', 'm'},
	types.ProtocolVersions.MINECRAFT_1_16_4.ID: {0x0A, 0x00, 0x00, 0x03, 0x00, 0x05, 'm', 'i', 'n', '_', 'y', 0xFF, 0xFF, 0xFF, 0xF8, 0x00},
	types.ProtocolVersions.MINECRAFT_1_17_1.ID: {0x0A, 0x00, 0x00, 0x03, 0x00, 0x05, 'm', 'i', 'n', '_', 'y', 0xFF, 0xFF, 0xFF, 0xF0, 0x00},
	types.ProtocolVersions.MINECRAFT_1_18.ID:   {0x0A, 0x00, 0x00, 0x03, 0x00, 0x05, 'm', 'i', 'n', '_', 'y', 0xFF, 0xFF, 0xFF, 0xE0, 0x00},
	types.ProtocolVersions.MINECRAFT_1_18_2.ID: {0x0A, 0x00, 0x00, 0x03, 0x00, 0x05, 'm', 'i', 'n', '_', 'y', 0xFF, 0xFF, 0xFF, 0xC0, 0x00},
}

func (r registryCodecs) DimensionTypeFor(version types.ProtocolVersion) []byte {
	if r[version.ID] != nil {
		return dimensionTypes[version.ID]
	}

	return nil
}

// A play login before 1.20.2 carries the registries, which the packet
// encoded at the latest version has nothing of: they come from the source
// the registry was built with, each version's own -- a 1.19.4 login carries
// 1.19.4's and not 1.20's, which the chain writes in on the way down, a
// 1.19.3 login 1.19.3's and neither of the others', a 1.19.1 login
// 1.19.1's, a 1.19 login 1.19's, a 1.18.2 login 1.18.2's, with the
// dimension type it spells out from the same source, a 1.18 login 1.18's,
// registries and dimension type both, a 1.17.1 login 1.17.1's, the
// same two, a 1.16.4 login 1.16.4's, and a 1.16.1 login 1.16.1's
// dimension types and the name of the one it is put into -- and a registry built
// without one refuses the login rather than send it without them. Every other version's login is untouched by the source, since none
// of them reads registries there.
func TestEncodeClientboundWritesTheRegistriesIntoALoginBefore1_20_2(t *testing.T) {
	codecs := registryCodecs{
		types.ProtocolVersions.MINECRAFT_1_16_1.ID: {0x0A, 0x00, 0x00, 0x01, 0x00, 0x01, 0x59, 0x09, 0x00},
		types.ProtocolVersions.MINECRAFT_1_16_4.ID: {0x0A, 0x00, 0x00, 0x01, 0x00, 0x01, 0x5A, 0x08, 0x00},
		types.ProtocolVersions.MINECRAFT_1_17_1.ID: {0x0A, 0x00, 0x00, 0x01, 0x00, 0x01, 0x5B, 0x07, 0x00},
		types.ProtocolVersions.MINECRAFT_1_18.ID:   {0x0A, 0x00, 0x00, 0x01, 0x00, 0x01, 0x5C, 0x06, 0x00},
		types.ProtocolVersions.MINECRAFT_1_18_2.ID: {0x0A, 0x00, 0x00, 0x01, 0x00, 0x01, 0x5D, 0x05, 0x00},
		types.ProtocolVersions.MINECRAFT_1_19.ID:   {0x0A, 0x00, 0x00, 0x01, 0x00, 0x01, 0x5E, 0x04, 0x00},
		types.ProtocolVersions.MINECRAFT_1_19_1.ID: {0x0A, 0x00, 0x00, 0x01, 0x00, 0x01, 0x5F, 0x00, 0x00},
		types.ProtocolVersions.MINECRAFT_1_19_3.ID: {0x0A, 0x00, 0x00, 0x01, 0x00, 0x01, 0x60, 0x01, 0x00},
		types.ProtocolVersions.MINECRAFT_1_19_4.ID: {0x0A, 0x00, 0x00, 0x01, 0x00, 0x01, 0x61, 0x02, 0x00},
		types.ProtocolVersions.MINECRAFT_1_20.ID:   {0x0A, 0x00, 0x00, 0x01, 0x00, 0x01, 0x62, 0x03, 0x00},
	}
	login := &clientboundPlay.LoginClientboundPacket{EntityId: 1, Dimensions: []string{"minecraft:overworld"}, SpawnInfo: clientboundPlay.SpawnInfo{Dimension: "minecraft:overworld"}}

	for _, version := range types.SupportedProtocolVersions[24:38] {
		body, err := NewDefaultRegistry(codecs).EncodeClientbound(types.PhasePlay, version, login)
		if err != nil {
			t.Fatalf("protocol %d: EncodeClientbound() error: %v", version.ID, err)
		}

		// 1.17 reads 1.17.1's login as it stands, registries and dimension
		// type included: nothing rewrites the login on the step between them.
		// Nor does anything on the steps from 1.16.4 to 1.16.3 and on to
		// 1.16.2, or on the one from 1.16.1 to 1.16.
		source := version.ID
		switch source {
		case types.ProtocolVersions.MINECRAFT_1_17.ID:
			source = types.ProtocolVersions.MINECRAFT_1_17_1.ID
		case types.ProtocolVersions.MINECRAFT_1_16_2.ID, types.ProtocolVersions.MINECRAFT_1_16_3.ID:
			source = types.ProtocolVersions.MINECRAFT_1_16_4.ID
		case types.ProtocolVersions.MINECRAFT_1_16.ID:
			source = types.ProtocolVersions.MINECRAFT_1_16_1.ID
		}

		if !bytes.Contains(body, codecs[source]) {
			t.Errorf("protocol %d: the login % x does not carry its registries % x", version.ID, body, codecs[source])
		}

		// 1.18.2, 1.18, 1.17.1 and 1.16.4 spell the dimension type out behind the
		// registries, each its own, 1.16.1 names its own there, and no other
		// version does either.
		for other, dimensionType := range dimensionTypes {
			if spelled, want := bytes.Contains(body, dimensionType), source == other; spelled != want {
				t.Errorf("protocol %d: the login spells protocol %d's dimension type out: %t, want %t", version.ID, other, spelled, want)
			}
		}

		for other, codec := range codecs {
			if other != source && bytes.Contains(body, codec) {
				t.Errorf("protocol %d: the login carries protocol %d's registries", version.ID, other)
			}
		}

		if _, err := NewDefaultRegistry(nil).EncodeClientbound(types.PhasePlay, version, login); err == nil {
			t.Errorf("protocol %d: EncodeClientbound() of a login with no registries succeeded, want a refusal", version.ID)
		}
	}

	// A registry with 1.20's registries and not 1.19.4's refuses the 1.19.4
	// login, one with 1.19.4's and not 1.19.3's the 1.19.3 login, one with
	// 1.19.3's and not 1.19.1's the 1.19.1 login, one with 1.19.1's and not
	// 1.19's the 1.19 login, one with 1.19's and not 1.18.2's the 1.18.2
	// login, one with 1.18.2's and not 1.18's the 1.18 login, and one with
	// 1.18's and not 1.17.1's the 1.17.1 login, one with 1.17.1's and
	// not 1.16.4's the 1.16.4 login, and one with 1.16.4's and not 1.16.1's
	// the 1.16.1 login: the chain does not hand a version another's.
	if _, err := NewDefaultRegistry(registryCodecs{types.ProtocolVersions.MINECRAFT_1_20.ID: codecs[types.ProtocolVersions.MINECRAFT_1_20.ID]}).EncodeClientbound(types.PhasePlay, types.ProtocolVersions.MINECRAFT_1_19_4, login); err == nil {
		t.Error("EncodeClientbound() of a 1.19.4 login with only 1.20's registries succeeded, want a refusal")
	}

	if _, err := NewDefaultRegistry(registryCodecs{types.ProtocolVersions.MINECRAFT_1_19_4.ID: codecs[types.ProtocolVersions.MINECRAFT_1_19_4.ID]}).EncodeClientbound(types.PhasePlay, types.ProtocolVersions.MINECRAFT_1_19_3, login); err == nil {
		t.Error("EncodeClientbound() of a 1.19.3 login with only 1.19.4's registries succeeded, want a refusal")
	}

	if _, err := NewDefaultRegistry(registryCodecs{types.ProtocolVersions.MINECRAFT_1_19_3.ID: codecs[types.ProtocolVersions.MINECRAFT_1_19_3.ID]}).EncodeClientbound(types.PhasePlay, types.ProtocolVersions.MINECRAFT_1_19_1, login); err == nil {
		t.Error("EncodeClientbound() of a 1.19.1 login with only 1.19.3's registries succeeded, want a refusal")
	}

	if _, err := NewDefaultRegistry(registryCodecs{types.ProtocolVersions.MINECRAFT_1_19_1.ID: codecs[types.ProtocolVersions.MINECRAFT_1_19_1.ID]}).EncodeClientbound(types.PhasePlay, types.ProtocolVersions.MINECRAFT_1_19, login); err == nil {
		t.Error("EncodeClientbound() of a 1.19 login with only 1.19.1's registries succeeded, want a refusal")
	}

	if _, err := NewDefaultRegistry(registryCodecs{types.ProtocolVersions.MINECRAFT_1_19.ID: codecs[types.ProtocolVersions.MINECRAFT_1_19.ID]}).EncodeClientbound(types.PhasePlay, types.ProtocolVersions.MINECRAFT_1_18_2, login); err == nil {
		t.Error("EncodeClientbound() of a 1.18.2 login with only 1.19's registries succeeded, want a refusal")
	}

	if _, err := NewDefaultRegistry(registryCodecs{types.ProtocolVersions.MINECRAFT_1_18_2.ID: codecs[types.ProtocolVersions.MINECRAFT_1_18_2.ID]}).EncodeClientbound(types.PhasePlay, types.ProtocolVersions.MINECRAFT_1_18, login); err == nil {
		t.Error("EncodeClientbound() of a 1.18 login with only 1.18.2's registries succeeded, want a refusal")
	}

	if _, err := NewDefaultRegistry(registryCodecs{types.ProtocolVersions.MINECRAFT_1_18.ID: codecs[types.ProtocolVersions.MINECRAFT_1_18.ID]}).EncodeClientbound(types.PhasePlay, types.ProtocolVersions.MINECRAFT_1_17_1, login); err == nil {
		t.Error("EncodeClientbound() of a 1.17.1 login with only 1.18's registries succeeded, want a refusal")
	}

	if _, err := NewDefaultRegistry(registryCodecs{types.ProtocolVersions.MINECRAFT_1_17_1.ID: codecs[types.ProtocolVersions.MINECRAFT_1_17_1.ID]}).EncodeClientbound(types.PhasePlay, types.ProtocolVersions.MINECRAFT_1_16_4, login); err == nil {
		t.Error("EncodeClientbound() of a 1.16.4 login with only 1.17.1's registries succeeded, want a refusal")
	}

	if _, err := NewDefaultRegistry(registryCodecs{types.ProtocolVersions.MINECRAFT_1_16_4.ID: codecs[types.ProtocolVersions.MINECRAFT_1_16_4.ID]}).EncodeClientbound(types.PhasePlay, types.ProtocolVersions.MINECRAFT_1_16_1, login); err == nil {
		t.Error("EncodeClientbound() of a 1.16.1 login with only 1.16.4's registries succeeded, want a refusal")
	}

	// 1.15.2 reads nothing of a registry out of its login, 1.15.1 and 1.15
	// below it read the same login, 1.14.4, 1.14.3, 1.14.2, 1.14.1 and 1.14 that login less its
	// seed and its last flag, and 1.13.2, 1.13.1, 1.13, 1.12.2, 1.12.1, 1.12, 1.11.1, 1.11, 1.10, 1.9.3, 1.9.2, 1.9.1, 1.9, 1.8, 1.7.6 and 1.7.2 theirs with the difficulty and
	// without the view distance, so theirs
	// carries no version's: not the registries, not a dimension type, not a
	// name. It comes down the same chain all the same, which refuses it
	// above without what 1.16.1's login is made of.
	for _, oldest := range types.SupportedProtocolVersions[:24] {
		body, err := NewDefaultRegistry(codecs).EncodeClientbound(types.PhasePlay, oldest, login)
		if err != nil {
			t.Fatalf("protocol %d: EncodeClientbound() error: %v", oldest.ID, err)
		}

		for other, codec := range codecs {
			if bytes.Contains(body, codec) {
				t.Errorf("protocol %d: the login carries protocol %d's registries", oldest.ID, other)
			}
		}

		for other, dimensionType := range dimensionTypes {
			if bytes.Contains(body, dimensionType) {
				t.Errorf("protocol %d: the login spells protocol %d's dimension type out", oldest.ID, other)
			}
		}

		if _, err := NewDefaultRegistry(nil).EncodeClientbound(types.PhasePlay, oldest, login); err == nil {
			t.Errorf("protocol %d: EncodeClientbound() of a login with no registries above it succeeded, want a refusal", oldest.ID)
		}
	}

	codec := codecs

	for _, version := range types.SupportedProtocolVersions[38:] {
		with, err := NewDefaultRegistry(codec).EncodeClientbound(types.PhasePlay, version, login)
		if err != nil {
			t.Fatalf("protocol %d: EncodeClientbound() error: %v", version.ID, err)
		}

		without, err := NewDefaultRegistry(nil).EncodeClientbound(types.PhasePlay, version, login)
		if err != nil {
			t.Fatalf("protocol %d: EncodeClientbound() error: %v", version.ID, err)
		}

		if !bytes.Equal(with, without) {
			t.Errorf("protocol %d: the login differs with and without a registry codec, want it untouched", version.ID)
		}
	}
}

// 1.17 alone takes an entity out of the world with the id and nothing else,
// where 1.17.1 and everything above it read a list: the packet keeps its id
// on the step between the two and loses its count.
func TestEncodeClientboundRemovesOneEntityToAPacketOn1_17(t *testing.T) {
	removal := &clientboundPlay.RemoveEntitiesClientboundPacket{EntityIds: []int32{128}}

	cases := []struct {
		version types.ProtocolVersion
		id      byte
		want    []byte
	}{
		// 1.16.4 reads the list as well, so the count the 1.17.1 step took
		// off goes back in front on the step below it.
		{types.ProtocolVersions.MINECRAFT_1_16_4, 0x36, []byte{0x01, 0x80, 0x01}},
		{types.ProtocolVersions.MINECRAFT_1_16_3, 0x36, []byte{0x01, 0x80, 0x01}},
		{types.ProtocolVersions.MINECRAFT_1_16_2, 0x36, []byte{0x01, 0x80, 0x01}},
		{types.ProtocolVersions.MINECRAFT_1_16_1, 0x37, []byte{0x01, 0x80, 0x01}},
		{types.ProtocolVersions.MINECRAFT_1_16, 0x37, []byte{0x01, 0x80, 0x01}},
		{types.ProtocolVersions.MINECRAFT_1_17, 0x3A, []byte{0x80, 0x01}},
		{types.ProtocolVersions.MINECRAFT_1_17_1, 0x3A, []byte{0x01, 0x80, 0x01}},
	}

	for _, c := range cases {
		body, err := NewDefaultRegistry(nil).EncodeClientbound(types.PhasePlay, c.version, removal)
		if err != nil {
			t.Fatalf("protocol %d: EncodeClientbound() error: %v", c.version.ID, err)
		}

		if !bytes.HasSuffix(body, c.want) || len(body) != len(c.want)+1 || body[0] != c.id {
			t.Errorf("protocol %d: the removal is % x, want the id %#x and % x", c.version.ID, body, c.id, c.want)
		}
	}

	several := &clientboundPlay.RemoveEntitiesClientboundPacket{EntityIds: []int32{1, 2}}
	if _, err := NewDefaultRegistry(nil).EncodeClientbound(types.PhasePlay, types.ProtocolVersions.MINECRAFT_1_17, several); err == nil {
		t.Error("EncodeClientbound() of two entities in one 1.17 removal succeeded, want a refusal")
	}
}

// 1.16.4 moved to 754 over nothing this server speaks: 1.16.3's jar numbers
// every packet as 1.16.4's does and lays every one of them out alike, so the
// tables give 753 the ids they give 754, packet for packet, and no
// transformer sits on the step between the two. 1.16.3 moved to 753 over
// less still -- its jar is 1.16.2's but for the version it names and five
// classes of the mob and its pathfinding -- so 751 stands to 753 as 753 does to 754.
// And 1.16.1 moved to 736 over two Realms screens, so 735 stands to 736 the
// same way, as 575 does to 578 and 573 to 575: neither 1.15.2's fixes nor
// 1.15.1's reach a packet or a class that reads or writes one. And 490 to
// 498: what 1.14.4 added is a packet this server never sends, registered
// behind every one it does. And 485 to 490: 1.14.3 added no packet and
// moved none, and changed the body of none this server sends or reads. And
// 480 to 485: no packet class of 1.14.2's jar differs from 1.14.1's by a
// byte, nor the class that registers them. And 477 to 480: 1.14.1 added no
// packet and moved none, and the two whose bodies it changed -- the custom
// payload, which gained a debug channel, and the explosion, which floors
// where it truncated -- are written and read field for field as before.
// And 401 to 404: 1.13.2 added no packet and moved none, and what it changed
// on the wire is the item stack, which nothing this server sends or reads
// carries. And 393 to 401: 1.13.1 added no packet and moved none, and what
// it changed of the bodies is nothing this server sends or reads.
func TestProtocolsOnAnEmptyStepAreNumberedAndLaidOutAsTheOneAbove(t *testing.T) {
	steps := []struct{ older, newer types.ProtocolVersion }{
		{types.ProtocolVersions.MINECRAFT_1_13, types.ProtocolVersions.MINECRAFT_1_13_1},
		{types.ProtocolVersions.MINECRAFT_1_13_1, types.ProtocolVersions.MINECRAFT_1_13_2},
		{types.ProtocolVersions.MINECRAFT_1_14, types.ProtocolVersions.MINECRAFT_1_14_1},
		{types.ProtocolVersions.MINECRAFT_1_14_1, types.ProtocolVersions.MINECRAFT_1_14_2},
		{types.ProtocolVersions.MINECRAFT_1_14_2, types.ProtocolVersions.MINECRAFT_1_14_3},
		{types.ProtocolVersions.MINECRAFT_1_14_3, types.ProtocolVersions.MINECRAFT_1_14_4},
		{types.ProtocolVersions.MINECRAFT_1_15, types.ProtocolVersions.MINECRAFT_1_15_1},
		{types.ProtocolVersions.MINECRAFT_1_15_1, types.ProtocolVersions.MINECRAFT_1_15_2},
		{types.ProtocolVersions.MINECRAFT_1_16, types.ProtocolVersions.MINECRAFT_1_16_1},
		{types.ProtocolVersions.MINECRAFT_1_16_2, types.ProtocolVersions.MINECRAFT_1_16_3},
		{types.ProtocolVersions.MINECRAFT_1_16_3, types.ProtocolVersions.MINECRAFT_1_16_4},
	}

	for _, step := range steps {
		older, newer := step.older.ID, step.newer.ID
		olderName, newerName := step.older.Names[0], step.newer.Names[0]

		same := func(name string, ids packetIds) {
			olderId, olderOk := ids[older]
			newerId, newerOk := ids[newer]

			if olderOk != newerOk || olderId != newerId {
				t.Errorf("%s: %s has id %#x (%t) and %s %#x (%t), want the two alike", name, olderName, olderId, olderOk, newerName, newerId, newerOk)
			}
		}

		for _, packet := range serverboundPackets {
			same(packet.packet.Name(), packet.ids)
		}

		for _, packet := range clientboundPackets {
			same(packet.packet.Name(), packet.ids)
		}

		registry := NewDefaultRegistry(nil)
		for key := range registry.upgrades {
			if key.ProtocolID == older {
				t.Errorf("an upgrade of %s is registered from %s, want none: %s reads it as sent", key.PacketType.Name(), olderName, newerName)
			}
		}

		for key := range registry.downgrades {
			if key.ProtocolID == newer {
				t.Errorf("a downgrade of %s is registered at %s, want none: %s reads it as sent", key.PacketType.Name(), newerName, olderName)
			}
		}

		// What the chain makes of a packet is then the same bytes for both.
		removal := &clientboundPlay.RemoveEntitiesClientboundPacket{EntityIds: []int32{128}}

		olderBody, err := registry.EncodeClientbound(types.PhasePlay, step.older, removal)
		if err != nil {
			t.Fatalf("%s: EncodeClientbound() error: %v", olderName, err)
		}

		newerBody, err := registry.EncodeClientbound(types.PhasePlay, step.newer, removal)
		if err != nil {
			t.Fatalf("%s: EncodeClientbound() error: %v", newerName, err)
		}

		if !bytes.Equal(olderBody, newerBody) {
			t.Errorf("%s is sent % x and %s % x, want the same bytes", olderName, olderBody, newerName, newerBody)
		}
	}
}

// 1.16.1 numbers the play phase its own way, read off its jar's
// registrations: what this server sends between the chunk blocks update
// 1.16.2 retired, at 0x0F, and the section blocks update it added, at 0x3B,
// sits one higher, and the swing, behind the recipe book update 1.16.2 split
// in two, one lower. Everything else is numbered as on 1.16.2, and two
// packets are laid out differently, both on the way down.
func TestProtocol736IsNumberedAs751ButForTwoStretches(t *testing.T) {
	older, newer := types.ProtocolVersions.MINECRAFT_1_16_1.ID, types.ProtocolVersions.MINECRAFT_1_16_2.ID

	for _, packet := range serverboundPackets {
		olderId, olderOk := packet.ids[older]
		newerId, newerOk := packet.ids[newer]

		want := newerId
		if packet.phase == types.PhasePlay && newerId >= 0x1F {
			want--
		}

		if olderOk != newerOk || olderId != want {
			t.Errorf("%s: 1.16.1 has id %#x (%t), want %#x (%t)", packet.packet.Name(), olderId, olderOk, want, newerOk)
		}
	}

	for _, packet := range clientboundPackets {
		olderId, olderOk := packet.ids[older]
		newerId, newerOk := packet.ids[newer]

		want := newerId
		if packet.phase == types.PhasePlay && newerId >= 0x0F && newerId <= 0x3A {
			want++
		}

		if olderOk != newerOk || olderId != want {
			t.Errorf("%s: 1.16.1 has id %#x (%t), want %#x (%t)", packet.packet.Name(), olderId, olderOk, want, newerOk)
		}
	}

	// The ids the jar gives the packets that moved.
	moved := map[reflect.Type]types.PacketId{
		// The swing, under the name the latest version knows it by.
		reflect.TypeOf(serverboundPlay.PunchServerboundPacket{}):               0x2B,
		reflect.TypeOf(clientboundCommon.KeepAliveClientboundPacket{}):         0x20,
		reflect.TypeOf(clientboundPlay.LevelChunkWithLightClientboundPacket{}): 0x21,
		reflect.TypeOf(clientboundPlay.LightUpdateClientboundPacket{}):         0x24,
		reflect.TypeOf(clientboundPlay.LoginClientboundPacket{}):               0x25,
		reflect.TypeOf(clientboundPlay.PlayerPositionClientboundPacket{}):      0x35,
		reflect.TypeOf(clientboundPlay.RemoveEntitiesClientboundPacket{}):      0x37,
	}

	for _, packet := range serverboundPackets {
		if want, ok := moved[packet.packet]; ok && packet.phase == types.PhasePlay && packet.ids[older] != want {
			t.Errorf("%s: 1.16.1 has id %#x, want %#x", packet.packet.Name(), packet.ids[older], want)
		}
	}

	for _, packet := range clientboundPackets {
		if want, ok := moved[packet.packet]; ok && packet.phase == types.PhasePlay && packet.ids[older] != want {
			t.Errorf("%s: 1.16.1 has id %#x, want %#x", packet.packet.Name(), packet.ids[older], want)
		}
	}

	registry := NewDefaultRegistry(nil)
	for key := range registry.upgrades {
		if key.ProtocolID == older {
			t.Errorf("an upgrade of %s is registered from 1.16.1, want none: 1.16.2 reads it as sent", key.PacketType.Name())
		}
	}

	downgrades := 0
	for key := range registry.downgrades {
		if key.ProtocolID == newer {
			downgrades++
		}
	}

	if downgrades != 3 {
		t.Errorf("%d downgrades are registered at 1.16.2, want the login, the chunk and the chunk with section light, for its chunk", downgrades)
	}
}

// 1.15.2 numbers the play phase its own way, read off its jar's
// registrations. Of what this server reads, everything behind the jigsaw
// generate 1.16 added at 0x0F sits one lower. Of what it sends, everything
// from the add global entity 1.16 retired, at 0x02, sits one higher, up to
// the spawn position: 1.16 moved that from 0x4E to 0x42, so what lies between
// the two is numbered alike, and what lies behind them one higher again.
// Four packets are laid out differently, all on the way down.
func TestProtocol578IsNumberedAs735ButForTheStretchesAroundFourPackets(t *testing.T) {
	older, newer := types.ProtocolVersions.MINECRAFT_1_15_2.ID, types.ProtocolVersions.MINECRAFT_1_16.ID

	for _, packet := range serverboundPackets {
		olderId, olderOk := packet.ids[older]
		newerId, newerOk := packet.ids[newer]

		want := newerId
		if packet.phase == types.PhasePlay && newerId >= 0x10 {
			want--
		}

		if olderOk != newerOk || olderId != want {
			t.Errorf("%s: 1.15.2 has id %#x (%t), want %#x (%t)", packet.packet.Name(), olderId, olderOk, want, newerOk)
		}
	}

	for _, packet := range clientboundPackets {
		olderId, olderOk := packet.ids[older]
		newerId, newerOk := packet.ids[newer]

		want := newerId

		switch {
		case packet.phase != types.PhasePlay:
		case newerId == 0x42:
			want = 0x4E
		case newerId >= 0x02 && newerId < 0x42, newerId >= 0x4E:
			want++
		}

		if olderOk != newerOk || olderId != want {
			t.Errorf("%s: 1.15.2 has id %#x (%t), want %#x (%t)", packet.packet.Name(), olderId, olderOk, want, newerOk)
		}
	}

	registry := NewDefaultRegistry(nil)
	for key := range registry.upgrades {
		if key.ProtocolID == older {
			t.Errorf("an upgrade of %s is registered from 1.15.2, want none: 1.16 reads it as sent", key.PacketType.Name())
		}
	}

	downgrades := 0
	for key := range registry.downgrades {
		if key.ProtocolID == newer {
			downgrades++
		}
	}

	if downgrades != 5 {
		t.Errorf("%d downgrades are registered at 1.16, want the login success, the login, the chunk, the light and the chunk with section light, for both", downgrades)
	}
}

// 1.14.4 numbers the play phase its own way as well, read off its jar's
// registrations. What this server reads is numbered alike: 1.15 added no
// serverbound packet and retired none. Of what it sends, everything behind
// 0x08 sits one lower: 1.14.4's block break acknowledgement is the last
// packet of the phase, which 1.15 moved up to 0x08. Three packets are laid
// out differently, all on the way down.
func TestProtocol498IsNumberedAs573ButBehindTheBlockBreakAcknowledgement(t *testing.T) {
	older, newer := types.ProtocolVersions.MINECRAFT_1_14_4.ID, types.ProtocolVersions.MINECRAFT_1_15.ID

	for _, packet := range serverboundPackets {
		olderId, olderOk := packet.ids[older]
		newerId, newerOk := packet.ids[newer]

		if olderOk != newerOk || olderId != newerId {
			t.Errorf("%s: 1.14.4 has id %#x (%t), want %#x (%t)", packet.packet.Name(), olderId, olderOk, newerId, newerOk)
		}
	}

	for _, packet := range clientboundPackets {
		olderId, olderOk := packet.ids[older]
		newerId, newerOk := packet.ids[newer]

		want := newerId
		if packet.phase == types.PhasePlay && newerId > 0x08 {
			want--
		}

		if olderOk != newerOk || olderId != want {
			t.Errorf("%s: 1.14.4 has id %#x (%t), want %#x (%t)", packet.packet.Name(), olderId, olderOk, want, newerOk)
		}
	}

	registry := NewDefaultRegistry(nil)
	for key := range registry.upgrades {
		if key.ProtocolID == older {
			t.Errorf("an upgrade of %s is registered from 1.14.4, want none: 1.15 reads it as sent", key.PacketType.Name())
		}
	}

	downgrades := 0
	for key := range registry.downgrades {
		if key.ProtocolID == newer {
			downgrades++
		}
	}

	if downgrades != 4 {
		t.Errorf("%d downgrades are registered at 1.15, want the login, the chunk, the add player and the chunk with section light, for its chunk", downgrades)
	}
}

// 1.13.2 numbers the play phase its own way, read off its jar's
// registrations, and every id below was read there. The chunk packet, the
// light update and the chunk cache centre have no id on it, and the chunk
// with section light has one on it alone. Four packets are laid out
// differently, all on the way down: the login, the spawn position the game
// event goes out as, the entity metadata and the chunk with its light.
func TestProtocol404IsNumberedByItsOwnJar(t *testing.T) {
	older, newer := types.ProtocolVersions.MINECRAFT_1_13_2.ID, types.ProtocolVersions.MINECRAFT_1_14.ID

	serverbound := map[reflect.Type]types.PacketId{
		reflect.TypeOf(serverboundCommon.KeepAliveServerboundPacket{}):                0x0E,
		reflect.TypeOf(serverboundPlay.AcceptTeleportationServerboundPacket{}):        0x00,
		reflect.TypeOf(serverboundPlay.MovePlayerPositionServerboundPacket{}):         0x10,
		reflect.TypeOf(serverboundPlay.MovePlayerPositionRotationServerboundPacket{}): 0x11,
		reflect.TypeOf(serverboundPlay.MovePlayerRotationServerboundPacket{}):         0x12,
		reflect.TypeOf(serverboundPlay.MovePlayerStatusServerboundPacket{}):           0x0F,
		reflect.TypeOf(serverboundPlay.PlayerCommandServerboundPacket{}):              0x19,
		reflect.TypeOf(serverboundPlay.PlayerInputServerboundPacket{}):                0x1A,
		reflect.TypeOf(serverboundPlay.PunchServerboundPacket{}):                      0x27,
	}

	for _, packet := range serverboundPackets {
		olderId, olderOk := packet.ids[older]
		newerId, newerOk := packet.ids[newer]

		want := newerId
		if packet.phase == types.PhasePlay && newerOk {
			id, ok := serverbound[packet.packet]
			if !ok {
				t.Errorf("%s: no 1.13.2 id is expected of it, and 1.14 has one", packet.packet.Name())
			}

			want = id
		}

		if olderOk != newerOk || olderId != want {
			t.Errorf("%s: 1.13.2 has id %#x (%t), want %#x (%t)", packet.packet.Name(), olderId, olderOk, want, newerOk)
		}
	}

	clientbound := map[reflect.Type]types.PacketId{
		reflect.TypeOf(clientboundConfiguration.UpdateTagsClientboundPacket{}):        0x55,
		reflect.TypeOf(clientboundPlay.AddEntityClientboundPacket{}):                  0x05,
		reflect.TypeOf(clientboundPlay.SwingAnimationClientboundPacket{}):             0x06,
		reflect.TypeOf(clientboundPlay.EntityPositionSyncClientboundPacket{}):         0x50,
		reflect.TypeOf(clientboundPlay.GameEventClientboundPacket{}):                  0x49,
		reflect.TypeOf(clientboundCommon.KeepAliveClientboundPacket{}):                0x21,
		reflect.TypeOf(clientboundPlay.LevelChunkWithSectionLightClientboundPacket{}): 0x22,
		reflect.TypeOf(clientboundPlay.LoginClientboundPacket{}):                      0x25,
		reflect.TypeOf(clientboundPlay.PlayerInfoRemoveClientboundPacket{}):           0x30,
		reflect.TypeOf(clientboundPlay.PlayerInfoUpdateClientboundPacket{}):           0x30,
		reflect.TypeOf(clientboundPlay.PlayerPositionClientboundPacket{}):             0x32,
		reflect.TypeOf(clientboundPlay.RemoveEntitiesClientboundPacket{}):             0x35,
		reflect.TypeOf(clientboundPlay.RotateHeadClientboundPacket{}):                 0x39,
		reflect.TypeOf(clientboundPlay.SetEntityDataClientboundPacket{}):              0x3F,
	}

	absent := map[reflect.Type]bool{
		reflect.TypeOf(clientboundPlay.LevelChunkWithLightClientboundPacket{}): true,
		reflect.TypeOf(clientboundPlay.LightUpdateClientboundPacket{}):         true,
		reflect.TypeOf(clientboundPlay.SetChunkCacheCenterClientboundPacket{}): true,
	}

	for _, packet := range clientboundPackets {
		olderId, olderOk := packet.ids[older]
		newerId, newerOk := packet.ids[newer]

		want, wantOk := newerId, newerOk

		if packet.phase == types.PhasePlay {
			if id, ok := clientbound[packet.packet]; ok {
				want, wantOk = id, true
			} else if absent[packet.packet] {
				want, wantOk = 0, false
			} else if newerOk {
				t.Errorf("%s: no 1.13.2 id is expected of it, and 1.14 has one", packet.packet.Name())
			}
		}

		if olderOk != wantOk || olderId != want {
			t.Errorf("%s: 1.13.2 has id %#x (%t), want %#x (%t)", packet.packet.Name(), olderId, olderOk, want, wantOk)
		}
	}

	registry := NewDefaultRegistry(nil)
	for key := range registry.upgrades {
		if key.ProtocolID == older {
			t.Errorf("an upgrade of %s is registered from 1.13.2, want none: 1.14 reads it as sent", key.PacketType.Name())
		}
	}

	downgraded := map[reflect.Type]bool{}
	for key := range registry.downgrades {
		if key.ProtocolID == newer {
			downgraded[key.PacketType] = true
		}
	}

	want := map[reflect.Type]bool{
		reflect.TypeOf(clientboundPlay.LoginClientboundPacket{}):                      true,
		reflect.TypeOf(clientboundPlay.GameEventClientboundPacket{}):                  true,
		reflect.TypeOf(clientboundPlay.SetEntityDataClientboundPacket{}):              true,
		reflect.TypeOf(clientboundPlay.LevelChunkWithSectionLightClientboundPacket{}): true,
	}

	if !reflect.DeepEqual(downgraded, want) {
		t.Errorf("the downgrades registered at 1.14 are %v, want the login, the game event, the entity metadata and the chunk with section light", downgraded)
	}
}

// The chunk with section light is carried down the chain as its two halves,
// each the way its own packet is carried, so that what the 1.14 step is
// given is the chunk and the light 1.14 is sent: the same bytes, one behind
// the other.
func TestTheChunkWithSectionLightArrivesAtTheStepAsTheTwoPackets1_14IsSent(t *testing.T) {
	registry := NewDefaultRegistry(nil)

	chunk := &clientboundPlay.LevelChunkWithLightClientboundPacket{
		X:           3,
		Z:           -4,
		SectionData: bytes.Repeat([]byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00}, 24),
		LightData: clientboundPlay.LightData{
			SkyLightMask:        []int64{1 << 5},
			BlockLightMask:      []int64{0},
			EmptySkyLightMask:   []int64{(1<<26 - 1) &^ (1 << 5)},
			EmptyBlockLightMask: []int64{1<<26 - 1},
			SkyLight:            [][]byte{bytes.Repeat([]byte{0xFF}, 2048)},
		},
	}

	light := &clientboundPlay.LightUpdateClientboundPacket{X: chunk.X, Z: chunk.Z, LightData: chunk.LightData}

	for _, version := range types.SupportedProtocolVersions[16:] {
		body := func(packet types.ClientboundPacket) []byte {
			t.Helper()

			packetType := reflect.TypeOf(packet).Elem()

			buf := new(bytes.Buffer)
			ms := streams.NewMinecraftStreamFromBuffer(buf)

			if err := packet.Encode(ms); err != nil {
				t.Fatalf("Encode() error: %v", err)
			}

			if err := ms.Flush(); err != nil {
				t.Fatalf("Flush() error: %v", err)
			}

			downgraded, err := registry.DowngradeBody(types.PhasePlay, packetType, version, buf.Bytes())
			if err != nil {
				t.Fatalf("protocol %d: DowngradeBody(%s) error: %v", version.ID, packetType.Name(), err)
			}

			return downgraded
		}

		chunkBody, lightBody := body(chunk), body(light)

		want := streams.AppendVarInt(nil, int32(len(chunkBody)))
		want = append(append(want, chunkBody...), lightBody...)

		if got := body(&clientboundPlay.LevelChunkWithSectionLightClientboundPacket{Chunk: chunk}); !bytes.Equal(got, want) {
			t.Errorf("protocol %d: the chunk with section light is not the chunk and the light that version is sent", version.ID)
		}
	}
}

// 1.8 numbers the play phase its own way, read off its jar's
// registrations: 1.9 registered the whole phase afresh in both directions.
// The handshake, the status and the login phases are numbered as 1.9's,
// and the chunk goes out as 1.8's map chunk bulk rather than its chunk
// data, under the bulk's id. Five packets are laid out differently on the
// way down, and two on the way up.
func TestProtocol47IsNumberedByItsOwnJar(t *testing.T) {
	older, newer := types.ProtocolVersions.MINECRAFT_1_8.ID, types.ProtocolVersions.MINECRAFT_1_9.ID

	serverbound := map[reflect.Type]types.PacketId{
		reflect.TypeOf(serverboundCommon.KeepAliveServerboundPacket{}):                0x00,
		reflect.TypeOf(serverboundPlay.MovePlayerPositionServerboundPacket{}):         0x04,
		reflect.TypeOf(serverboundPlay.MovePlayerPositionRotationServerboundPacket{}): 0x06,
		reflect.TypeOf(serverboundPlay.MovePlayerRotationServerboundPacket{}):         0x05,
		reflect.TypeOf(serverboundPlay.MovePlayerStatusServerboundPacket{}):           0x03,
		reflect.TypeOf(serverboundPlay.PlayerCommandServerboundPacket{}):              0x0B,
		reflect.TypeOf(serverboundPlay.PlayerInputServerboundPacket{}):                0x0C,
		reflect.TypeOf(serverboundPlay.PunchServerboundPacket{}):                      0x0A,
	}

	// 1.8 acknowledges no teleport: 1.9 is where the teleport took on its id.
	serverboundAbsent := map[reflect.Type]bool{
		reflect.TypeOf(serverboundPlay.AcceptTeleportationServerboundPacket{}): true,
	}

	for _, packet := range serverboundPackets {
		olderId, olderOk := packet.ids[older]
		newerId, newerOk := packet.ids[newer]

		want, wantOk := newerId, newerOk
		if packet.phase == types.PhasePlay {
			if id, ok := serverbound[packet.packet]; ok {
				want, wantOk = id, true
			} else if serverboundAbsent[packet.packet] {
				want, wantOk = 0, false
			} else if newerOk {
				t.Errorf("%s: no 1.8 id is expected of it, and 1.9 has one", packet.packet.Name())
			}
		}

		if olderOk != wantOk || olderId != want {
			t.Errorf("%s: 1.8 has id %#x (%t), want %#x (%t)", packet.packet.Name(), olderId, olderOk, want, wantOk)
		}
	}

	clientbound := map[reflect.Type]types.PacketId{
		reflect.TypeOf(clientboundPlay.AddEntityClientboundPacket{}):                  0x0C,
		reflect.TypeOf(clientboundPlay.SwingAnimationClientboundPacket{}):             0x0B,
		reflect.TypeOf(clientboundPlay.EntityPositionSyncClientboundPacket{}):         0x18,
		reflect.TypeOf(clientboundPlay.GameEventClientboundPacket{}):                  0x05,
		reflect.TypeOf(clientboundCommon.KeepAliveClientboundPacket{}):                0x00,
		reflect.TypeOf(clientboundPlay.LevelChunkWithSectionLightClientboundPacket{}): 0x26,
		reflect.TypeOf(clientboundPlay.LoginClientboundPacket{}):                      0x01,
		reflect.TypeOf(clientboundPlay.PlayerInfoRemoveClientboundPacket{}):           0x38,
		reflect.TypeOf(clientboundPlay.PlayerInfoUpdateClientboundPacket{}):           0x38,
		reflect.TypeOf(clientboundPlay.PlayerPositionClientboundPacket{}):             0x08,
		reflect.TypeOf(clientboundPlay.RemoveEntitiesClientboundPacket{}):             0x13,
		reflect.TypeOf(clientboundPlay.RotateHeadClientboundPacket{}):                 0x19,
		reflect.TypeOf(clientboundPlay.SetEntityDataClientboundPacket{}):              0x1C,
	}

	for _, packet := range clientboundPackets {
		olderId, olderOk := packet.ids[older]
		newerId, newerOk := packet.ids[newer]

		want, wantOk := newerId, newerOk
		if packet.phase == types.PhasePlay {
			if id, ok := clientbound[packet.packet]; ok {
				want, wantOk = id, true
			} else if newerOk {
				t.Errorf("%s: no 1.8 id is expected of it, and 1.9 has one", packet.packet.Name())
			}
		}

		if olderOk != wantOk || olderId != want {
			t.Errorf("%s: 1.8 has id %#x (%t), want %#x (%t)", packet.packet.Name(), olderId, olderOk, want, wantOk)
		}
	}

	registry := NewDefaultRegistry(nil)

	upgraded := map[reflect.Type]bool{}
	for key := range registry.upgrades {
		if key.ProtocolID == older {
			upgraded[key.PacketType] = true
		}
	}

	wantUpgraded := map[reflect.Type]bool{
		reflect.TypeOf(serverboundPlay.PunchServerboundPacket{}):         true,
		reflect.TypeOf(serverboundPlay.PlayerCommandServerboundPacket{}): true,
	}

	if !reflect.DeepEqual(upgraded, wantUpgraded) {
		t.Errorf("the upgrades registered from 1.8 are %v, want the swing and the player command", upgraded)
	}

	downgraded := map[reflect.Type]bool{}
	for key := range registry.downgrades {
		if key.ProtocolID == newer {
			downgraded[key.PacketType] = true
		}
	}

	wantDowngraded := map[reflect.Type]bool{
		reflect.TypeOf(clientboundPlay.PlayerPositionClientboundPacket{}):             true,
		reflect.TypeOf(clientboundPlay.EntityPositionSyncClientboundPacket{}):         true,
		reflect.TypeOf(clientboundPlay.AddEntityClientboundPacket{}):                  true,
		reflect.TypeOf(clientboundPlay.SetEntityDataClientboundPacket{}):              true,
		reflect.TypeOf(clientboundPlay.LevelChunkWithSectionLightClientboundPacket{}): true,
	}

	if !reflect.DeepEqual(downgraded, wantDowngraded) {
		t.Errorf("the downgrades registered at 1.9 are %v, want the player position, the teleport, the spawn player, the entity metadata and the chunk", downgraded)
	}

	// The player position comes out of the chain as 1.8 reads it: the
	// position, the rotation and the flags, with no teleport id behind.
	position := &clientboundPlay.PlayerPositionClientboundPacket{X: 8.5, Y: 65, Z: 8.5, Yaw: 90, TeleportId: 7}

	body, err := registry.EncodeClientbound(types.PhasePlay, types.ProtocolVersions.MINECRAFT_1_8, position)
	if err != nil {
		t.Fatalf("EncodeClientbound() error: %v", err)
	}

	if body[0] != 0x08 || len(body) != 1+3*8+2*4+1 {
		t.Errorf("the player position is % x, want id 0x08 and thirty-three bytes behind it", body)
	}
}

// 1.7.6 numbers every phase as 1.8 does, under every id this server speaks
// but the set compression, which 1.8 added and 1.7.6 has no id for. Twelve
// packets are laid out differently on the way down, the chunk among them,
// and seven on the way up.
func TestProtocol5IsNumberedAs47ButForTheSetCompression(t *testing.T) {
	older, newer := types.ProtocolVersions.MINECRAFT_1_7_6.ID, types.ProtocolVersions.MINECRAFT_1_8.ID

	for _, packet := range serverboundPackets {
		olderId, olderOk := packet.ids[older]
		newerId, newerOk := packet.ids[newer]

		if olderOk != newerOk || olderId != newerId {
			t.Errorf("%s: 1.7.6 has id %#x (%t), want 1.8's %#x (%t)", packet.packet.Name(), olderId, olderOk, newerId, newerOk)
		}
	}

	setCompression := reflect.TypeOf(clientboundLogin.SetCompressionClientboundPacket{})

	for _, packet := range clientboundPackets {
		olderId, olderOk := packet.ids[older]
		newerId, newerOk := packet.ids[newer]

		if packet.packet == setCompression {
			if olderOk {
				t.Errorf("%s: 1.7.6 has id %#x, want none for a packet 1.8 added", packet.packet.Name(), olderId)
			}

			continue
		}

		if olderOk != newerOk || olderId != newerId {
			t.Errorf("%s: 1.7.6 has id %#x (%t), want 1.8's %#x (%t)", packet.packet.Name(), olderId, olderOk, newerId, newerOk)
		}
	}

	registry := NewDefaultRegistry(nil)

	upgraded := map[reflect.Type]bool{}
	for key := range registry.upgrades {
		if key.ProtocolID == older {
			upgraded[key.PacketType] = true
		}
	}

	wantUpgraded := map[reflect.Type]bool{
		reflect.TypeOf(serverboundCommon.KeepAliveServerboundPacket{}):                true,
		reflect.TypeOf(login.EncryptionResponseServerboundPacket{}):                   true,
		reflect.TypeOf(serverboundPlay.MovePlayerPositionServerboundPacket{}):         true,
		reflect.TypeOf(serverboundPlay.MovePlayerPositionRotationServerboundPacket{}): true,
		reflect.TypeOf(serverboundPlay.PunchServerboundPacket{}):                      true,
		reflect.TypeOf(serverboundPlay.PlayerCommandServerboundPacket{}):              true,
		reflect.TypeOf(serverboundPlay.PlayerInputServerboundPacket{}):                true,
	}

	if !reflect.DeepEqual(upgraded, wantUpgraded) {
		t.Errorf("the upgrades registered from 1.7.6 are %v, want the keep alive, the encryption response, the two moves with a position, the swing, the player command and the player input", upgraded)
	}

	downgraded := map[reflect.Type]bool{}
	for key := range registry.downgrades {
		if key.ProtocolID == newer {
			downgraded[key.PacketType] = true
		}
	}

	wantDowngraded := map[reflect.Type]bool{
		reflect.TypeOf(clientboundCommon.KeepAliveClientboundPacket{}):                true,
		reflect.TypeOf(clientboundLogin.EncryptionRequestClientboundPacket{}):         true,
		reflect.TypeOf(clientboundPlay.LoginClientboundPacket{}):                      true,
		reflect.TypeOf(clientboundPlay.GameEventClientboundPacket{}):                  true,
		reflect.TypeOf(clientboundPlay.PlayerPositionClientboundPacket{}):             true,
		reflect.TypeOf(clientboundPlay.PlayerInfoUpdateClientboundPacket{}):           true,
		reflect.TypeOf(clientboundPlay.PlayerInfoRemoveClientboundPacket{}):           true,
		reflect.TypeOf(clientboundPlay.AddEntityClientboundPacket{}):                  true,
		reflect.TypeOf(clientboundPlay.RemoveEntitiesClientboundPacket{}):             true,
		reflect.TypeOf(clientboundPlay.EntityPositionSyncClientboundPacket{}):         true,
		reflect.TypeOf(clientboundPlay.RotateHeadClientboundPacket{}):                 true,
		reflect.TypeOf(clientboundPlay.SetEntityDataClientboundPacket{}):              true,
		reflect.TypeOf(clientboundPlay.LevelChunkWithSectionLightClientboundPacket{}): true,
	}

	if !reflect.DeepEqual(downgraded, wantDowngraded) {
		t.Errorf("the downgrades registered at 1.8 are %v, want the thirteen the 1.8 step rewrites", downgraded)
	}

	// The player position comes out of the chain as 1.7.6 reads it: the
	// position with the height at the eyes, the rotation and the on-ground
	// flag, thirty-three bytes behind its id.
	position := &clientboundPlay.PlayerPositionClientboundPacket{X: 8.5, Y: 65, Z: 8.5, Yaw: 90, TeleportId: 7}

	body, err := registry.EncodeClientbound(types.PhasePlay, types.ProtocolVersions.MINECRAFT_1_7_6, position)
	if err != nil {
		t.Fatalf("EncodeClientbound() error: %v", err)
	}

	if body[0] != 0x08 || len(body) != 1+3*8+2*4+1 || body[1+3*8+2*4] != 0x00 {
		t.Errorf("the player position is % x, want id 0x08, thirty-two bytes and an on-ground flag of false", body)
	}

	if y := math.Float64frombits(binary.BigEndian.Uint64(body[1+8:])); y <= 66.6 || y >= 66.7 {
		t.Errorf("the player position's height is %g, want 65 raised to the eyes", y)
	}
}

// 1.7.2 numbers every phase as 1.7.6 does, under every id this server
// speaks, and has no more of an id for the set compression than 1.7.6 has.
// One packet is laid out differently on the way down, the spawn player, and
// none on the way up.
func TestProtocol4IsNumberedAs5(t *testing.T) {
	older, newer := types.ProtocolVersions.MINECRAFT_1_7_2.ID, types.ProtocolVersions.MINECRAFT_1_7_6.ID

	for _, packet := range serverboundPackets {
		olderId, olderOk := packet.ids[older]
		newerId, newerOk := packet.ids[newer]

		if olderOk != newerOk || olderId != newerId {
			t.Errorf("%s: 1.7.2 has id %#x (%t), want 1.7.6's %#x (%t)", packet.packet.Name(), olderId, olderOk, newerId, newerOk)
		}
	}

	for _, packet := range clientboundPackets {
		olderId, olderOk := packet.ids[older]
		newerId, newerOk := packet.ids[newer]

		if olderOk != newerOk || olderId != newerId {
			t.Errorf("%s: 1.7.2 has id %#x (%t), want 1.7.6's %#x (%t)", packet.packet.Name(), olderId, olderOk, newerId, newerOk)
		}
	}

	registry := NewDefaultRegistry(nil)

	for key := range registry.upgrades {
		if key.ProtocolID == older {
			t.Errorf("an upgrade is registered from 1.7.2 for %v, want none: 1.7.2 sends everything this server reads as 1.7.6 does", key.PacketType)
		}
	}

	downgraded := map[reflect.Type]bool{}
	for key := range registry.downgrades {
		if key.ProtocolID == newer {
			downgraded[key.PacketType] = true
		}
	}

	wantDowngraded := map[reflect.Type]bool{
		reflect.TypeOf(clientboundPlay.AddEntityClientboundPacket{}): true,
	}

	if !reflect.DeepEqual(downgraded, wantDowngraded) {
		t.Errorf("the downgrades registered at 1.7.6 are %v, want the spawn player alone", downgraded)
	}
}

// 26.4 numbers everything it reads as 26.3 does, and everything it is sent
// in play one higher but the add entity, behind which it put a packet of its
// own. What the two do not share is the login's encryption: 26.3 has the
// request and the response, 26.4 the key exchange's four packets, and neither
// has an id for the other's. The brand is 26.4's alone because nothing older
// is sent one. Four packets are laid out differently on the way down, and
// none on the way up.
func TestProtocol778IsNumberedAs777ButForThePlayPhaseAndTheLoginItEncryptsItsOwnWay(t *testing.T) {
	older, newer := types.ProtocolVersions.MINECRAFT_26_3.ID, types.ProtocolVersions.MINECRAFT_26_4.ID

	onlyOlder := map[reflect.Type]bool{
		reflect.TypeOf(login.EncryptionResponseServerboundPacket{}):           true,
		reflect.TypeOf(clientboundLogin.EncryptionRequestClientboundPacket{}): true,
	}

	onlyNewer := map[reflect.Type]types.PacketId{
		reflect.TypeOf(login.KeyServerboundPacket{}):                              0x01,
		reflect.TypeOf(login.OptionsAppliedServerboundPacket{}):                   0x05,
		reflect.TypeOf(clientboundLogin.KeyClientboundPacket{}):                   0x01,
		reflect.TypeOf(clientboundLogin.ApplyOptionsClientboundPacket{}):          0x06,
		reflect.TypeOf(clientboundConfiguration.CustomPayloadClientboundPacket{}): 0x01,
	}

	seen := map[reflect.Type]bool{}

	check := func(name string, packetType reflect.Type, ids packetIds, shift types.PacketId) {
		olderId, olderOk := ids[older]
		newerId, newerOk := ids[newer]

		switch {
		case onlyOlder[packetType]:
			seen[packetType] = true

			if !olderOk || newerOk {
				t.Errorf("%s: 26.3 has an id (%t) and 26.4 has one (%t), want it on 26.3 alone", name, olderOk, newerOk)
			}
		case onlyNewer[packetType] != 0:
			seen[packetType] = true

			if olderOk || !newerOk || newerId != onlyNewer[packetType] {
				t.Errorf("%s: 26.3 has an id (%t) and 26.4 has %#x (%t), want it on 26.4 alone at %#x", name, olderOk, newerId, newerOk, onlyNewer[packetType])
			}
		case !olderOk && !newerOk:
			// A packet of the versions further down, which neither has.
		case olderOk != newerOk || newerId != olderId+shift:
			t.Errorf("%s: 26.4 has id %#x (%t), want 26.3's %#x (%t) and %d more", name, newerId, newerOk, olderId, olderOk, shift)
		}
	}

	for _, packet := range serverboundPackets {
		check(packet.packet.Name(), packet.packet, packet.ids, 0)
	}

	addEntity := reflect.TypeOf(clientboundPlay.AddEntityClientboundPacket{})

	for _, packet := range clientboundPackets {
		shift := types.PacketId(0)
		if packet.phase == types.PhasePlay && packet.packet != addEntity {
			shift = 1
		}

		check(packet.packet.Name(), packet.packet, packet.ids, shift)
	}

	if len(seen) != len(onlyOlder)+len(onlyNewer) {
		t.Errorf("found %d of the %d packets only one of the two versions has", len(seen), len(onlyOlder)+len(onlyNewer))
	}

	registry := NewDefaultRegistry(nil)

	for key := range registry.upgrades {
		if key.ProtocolID == older {
			t.Errorf("%s is upgraded from 26.3, want nothing a 26.3 client sends laid out differently", key.PacketType.Name())
		}
	}

	downgraded := map[reflect.Type]bool{}
	for key := range registry.downgrades {
		if key.ProtocolID == newer {
			downgraded[key.PacketType] = true
		}
	}

	wantDowngraded := map[reflect.Type]bool{
		reflect.TypeOf(clientboundLogin.LoginSuccessClientboundPacket{}):      true,
		reflect.TypeOf(clientboundPlay.LoginClientboundPacket{}):              true,
		reflect.TypeOf(clientboundPlay.AddEntityClientboundPacket{}):          true,
		reflect.TypeOf(clientboundPlay.EntityPositionSyncClientboundPacket{}): true,
	}

	if !reflect.DeepEqual(downgraded, wantDowngraded) {
		t.Errorf("the downgrades registered at 26.4 are %v, want the login success, the play login, the add entity and the entity position sync", downgraded)
	}

	// The entity position sync comes out of the step four bytes shorter, under
	// the id one lower: the head's yaw is what 26.3 has no field for.
	sync := &clientboundPlay.EntityPositionSyncClientboundPacket{EntityId: 2, X: 1, Y: 2, Z: 3, Yaw: 90, HeadYaw: 90, OnGround: true}

	latest, err := registry.EncodeClientbound(types.PhasePlay, types.ProtocolVersions.MINECRAFT_26_4, sync)
	if err != nil {
		t.Fatalf("EncodeClientbound() error: %v", err)
	}

	previous, err := registry.EncodeClientbound(types.PhasePlay, types.ProtocolVersions.MINECRAFT_26_3, sync)
	if err != nil {
		t.Fatalf("EncodeClientbound() error: %v", err)
	}

	if latest[0] != 0x24 || previous[0] != 0x23 || len(previous) != len(latest)-4 {
		t.Errorf("the entity position sync is % x on 26.4 and % x on 26.3, want ids 0x24 and 0x23 and four bytes fewer", latest, previous)
	}

	// A packet of one login is refused on the version that has the other.
	if _, err := registry.EncodeClientbound(types.PhaseLogin, types.ProtocolVersions.MINECRAFT_26_4, &clientboundLogin.EncryptionRequestClientboundPacket{}); err == nil {
		t.Error("an encryption request was encoded for 26.4, which has no packet for one")
	}

	if _, err := registry.EncodeClientbound(types.PhaseLogin, types.ProtocolVersions.MINECRAFT_26_3, &clientboundLogin.KeyClientboundPacket{}); err == nil {
		t.Error("a key packet was encoded for 26.3, which has no packet for one")
	}
}
