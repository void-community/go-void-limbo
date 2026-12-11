package client

import (
	"bytes"
	"io"
	"slices"
	"testing"

	"github.com/Shonz1/go-void-limbo/internal/testutil"
	clientboundLogin "github.com/Shonz1/go-void-limbo/packets/clientbound/login"
	"github.com/Shonz1/go-void-limbo/types"
)

// newExchangeClient is newLoginClient for a client on the version that
// exchanges keys, holding the server's exchange key and logged in as name.
func newExchangeClient(t *testing.T, sessionServer SessionServer, name string) *Client {
	t.Helper()

	client, _ := newExchangeClientAndPeer(t, sessionServer, name)

	return client
}

func newExchangeClientAndPeer(t *testing.T, sessionServer SessionServer, name string) (*Client, io.ReadWriter) {
	t.Helper()

	client, peer := newLoginClient(t, sessionServer)
	client.protocolVersion = types.ProtocolVersions.MINECRAFT_26_4
	client.exchangeKey = testutil.ExchangeKey()
	client.SetProfile(types.GameProfile{Username: name})

	return client, peer
}

func TestBeginKeyExchangeOffersTheExchangeKeyAndANewSalt(t *testing.T) {
	first := newExchangeClient(t, &testutil.FakeSessionServer{}, "Notch")
	second := newExchangeClient(t, &testutil.FakeSessionServer{}, "Notch")

	salt, publicKey, err := first.BeginKeyExchange()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !bytes.Equal(publicKey, testutil.ExchangeKey().PublicKey()) {
		t.Errorf("public key = % x, want the server's exchange key", publicKey)
	}

	// The salt is what keeps two logins' keys apart even if everything else
	// about them were the same.
	otherSalt, _, err := second.BeginKeyExchange()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if salt == otherSalt {
		t.Errorf("two connections were given the salt %d", salt)
	}

	// A second key packet would leave the client deriving its keys from one
	// salt and this end from another.
	if _, _, err := first.BeginKeyExchange(); err == nil {
		t.Error("error = nil, want a second key exchange refused")
	}

	// And a connection takes one login or the other, never both.
	if _, _, err := first.BeginEncryption(); err == nil {
		t.Error("error = nil, want an encryption request refused on a connection exchanging keys")
	}
}

func TestBeginKeyExchangeRefusesAConnectionThatCannotExchange(t *testing.T) {
	withoutKey := newExchangeClient(t, &testutil.FakeSessionServer{}, "Notch")
	withoutKey.exchangeKey = nil

	if _, _, err := withoutKey.BeginKeyExchange(); err == nil {
		t.Error("error = nil, want a server with no exchange key refused")
	}

	alreadyAsked := newExchangeClient(t, &testutil.FakeSessionServer{}, "Notch")

	if _, _, err := alreadyAsked.BeginEncryption(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if _, _, err := alreadyAsked.BeginKeyExchange(); err == nil {
		t.Error("error = nil, want a key exchange refused after an encryption request")
	}
}

// The whole of a 26.4 login's encryption, with the far end played the way the
// client plays it: the keys are derived on both sides, the session server is
// asked about the digest the client would have joined under, and only then is
// the connection put under the keys, each direction under its own.
func TestKeyExchangePutsTheConnectionUnderTheSessionKeys(t *testing.T) {
	authenticated := types.GameProfile{Uuid: "069a79f4-44e9-4726-a5be-fca90e38aaf5", Username: "Notch"}
	sessionServer := &testutil.FakeSessionServer{Profile: authenticated}

	client, peer := newExchangeClientAndPeer(t, sessionServer, "Notch")

	salt, serverKey, err := client.BeginKeyExchange()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	clientKey, keys := testutil.JoinExchange(t, client.ProtocolVersion().ID, salt, "Notch", serverKey)

	if err := client.CompleteKeyExchange(clientKey, keys.IntegrityDigest()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Nothing is encrypted by the exchange alone, and nothing may be until
	// Mojang has vouched for the login: an acknowledgement nobody asked for
	// gets no further than this.
	if err := client.ApplyEncryption(); err == nil {
		t.Fatal("error = nil, want encryption refused before the login is authenticated")
	}

	profile, err := client.Authenticate()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if profile.String() != authenticated.String() {
		t.Errorf("profile = %s, want the one the session server answered with %s", profile, authenticated)
	}

	// The client is asked about by the name it logged in under and by the
	// digest it derived from the same keys before it answered.
	if !slices.Equal(sessionServer.Usernames, []string{"Notch"}) || !slices.Equal(sessionServer.Hashes, []string{keys.AuthenticationDigest()}) {
		t.Errorf("asked about %v under %v, want Notch under %q", sessionServer.Usernames, sessionServer.Hashes, keys.AuthenticationDigest())
	}

	if err := client.ApplyEncryption(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	serverToClient, clientToServer := keys.InitializationVectors()

	// What the server writes is under the server's direction.
	read := make(chan []byte, 1)
	go func() {
		// A length, the login disconnect id, and a one character reason.
		frame := make([]byte, 4)
		if _, err := io.ReadFull(peer, frame); err != nil {
			t.Errorf("reading the packet: %v", err)
			close(read)

			return
		}

		read <- testutil.NewCipherWithIv(t, keys.ServerToClientKey(), serverToClient, true).Apply(frame)
	}()

	if err := client.WritePacket(&clientboundLogin.DisconnectClientboundPacket{Reason: "x"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := <-read; !bytes.Equal(got, []byte{0x03, 0x00, 0x01, 'x'}) {
		t.Errorf("the connection carried % x, want the packet under the server's key", got)
	}

	// And what the client writes is read under the client's: a login
	// acknowledgement, which is a length and the id.
	go func() {
		if _, err := peer.Write(testutil.NewCipherWithIv(t, keys.ClientToServerKey(), clientToServer, false).Apply([]byte{0x01, 0x03})); err != nil {
			t.Errorf("writing the packet: %v", err)
		}
	}()

	packet, _, err := client.ReadPacket()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got, want := packet.String(), "LoginAcknowledgedServerboundPacket{}"; got != want {
		t.Errorf("read %s, want %s", got, want)
	}

	// A connection is put under its keys once.
	if err := client.ApplyEncryption(); err == nil {
		t.Error("error = nil, want encryption refused a second time")
	}
}

func TestCompleteKeyExchangeRefusesAnAnswerItCannotTie(t *testing.T) {
	t.Run("an answer to nothing", func(t *testing.T) {
		client := newExchangeClient(t, &testutil.FakeSessionServer{}, "Notch")

		clientKey, keys := testutil.JoinExchange(t, client.ProtocolVersion().ID, 1, "Notch", testutil.ExchangeKey().PublicKey())

		if err := client.CompleteKeyExchange(clientKey, keys.IntegrityDigest()); err == nil {
			t.Error("error = nil, want an answer to a key packet that was never sent refused")
		}
	})

	// Each of these is a client that derived its keys from something other
	// than what this connection sent it, which is what the digest is for.
	for name, derive := range map[string]func(client *Client, salt int64, serverKey []byte) (int64, string, types.ProtocolId){
		"another salt": func(client *Client, salt int64, serverKey []byte) (int64, string, types.ProtocolId) {
			return salt + 1, "Notch", client.ProtocolVersion().ID
		},
		"another name": func(client *Client, salt int64, serverKey []byte) (int64, string, types.ProtocolId) {
			return salt, "Herobrine", client.ProtocolVersion().ID
		},
		"another version": func(client *Client, salt int64, serverKey []byte) (int64, string, types.ProtocolId) {
			return salt, "Notch", client.ProtocolVersion().ID + 1
		},
	} {
		t.Run(name, func(t *testing.T) {
			client := newExchangeClient(t, &testutil.FakeSessionServer{}, "Notch")

			salt, serverKey, err := client.BeginKeyExchange()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			usedSalt, usedName, usedProtocol := derive(client, salt, serverKey)
			clientKey, keys := testutil.JoinExchange(t, usedProtocol, usedSalt, usedName, serverKey)

			if err := client.CompleteKeyExchange(clientKey, keys.IntegrityDigest()); err == nil {
				t.Error("error = nil, want a digest over something else refused")
			}

			if client.sessionKeys != nil {
				t.Error("kept the session keys of an exchange that was refused")
			}
		})
	}

	t.Run("a key that is not one", func(t *testing.T) {
		client := newExchangeClient(t, &testutil.FakeSessionServer{}, "Notch")

		if _, _, err := client.BeginKeyExchange(); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if err := client.CompleteKeyExchange(testutil.KeyPair().PublicKey(), make([]byte, 32)); err == nil {
			t.Error("error = nil, want an RSA key refused")
		}
	})

	t.Run("a second answer", func(t *testing.T) {
		client := newExchangeClient(t, &testutil.FakeSessionServer{}, "Notch")

		salt, serverKey, err := client.BeginKeyExchange()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		clientKey, keys := testutil.JoinExchange(t, client.ProtocolVersion().ID, salt, "Notch", serverKey)

		if err := client.CompleteKeyExchange(clientKey, keys.IntegrityDigest()); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if err := client.CompleteKeyExchange(clientKey, keys.IntegrityDigest()); err == nil {
			t.Error("error = nil, want a second answer refused")
		}
	})
}

// A login Mojang has no record of is a connection that is never put under
// the keys, however many times it says it is ready to be.
func TestApplyEncryptionRefusesALoginTheSessionServerDidNotVouchFor(t *testing.T) {
	sessionServer := &testutil.FakeSessionServer{Err: io.ErrUnexpectedEOF}
	client := newExchangeClient(t, sessionServer, "Notch")

	if err := client.ApplyEncryption(); err == nil {
		t.Error("error = nil, want encryption refused before any key exchange")
	}

	salt, serverKey, err := client.BeginKeyExchange()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	clientKey, keys := testutil.JoinExchange(t, client.ProtocolVersion().ID, salt, "Notch", serverKey)

	if err := client.CompleteKeyExchange(clientKey, keys.IntegrityDigest()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if _, err := client.Authenticate(); err == nil {
		t.Fatal("error = nil, want the session server's refusal passed back")
	}

	if err := client.ApplyEncryption(); err == nil {
		t.Error("error = nil, want encryption refused for a login nobody vouched for")
	}
}

// A client that defers compression is told the threshold in the plain
// framing and goes on being written to that way, the login success included,
// until the threshold is applied.
func TestAnnounceCompressionFramesNothingUntilItIsApplied(t *testing.T) {
	client, buf := newTestClientOn(types.PhaseLogin, types.ProtocolVersions.MINECRAFT_26_4)

	if err := client.ApplyCompression(); err == nil {
		t.Error("error = nil, want a threshold nobody announced refused")
	}

	if err := client.AnnounceCompression(256); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// A length, the login phase's set compression id, and 256 as a var int.
	want := []byte{0x03, 0x03, 0x80, 0x02}
	if !bytes.Equal(buf.Bytes(), want) {
		t.Fatalf("wrote % x, want % x", buf.Bytes(), want)
	}

	if _, enabled := client.compression(); enabled {
		t.Error("compression is enabled, want it only announced")
	}

	buf.Reset()

	if err := client.WritePacket(&clientboundLogin.DisconnectClientboundPacket{Reason: "x"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// A length, the login disconnect id and a one character reason, with no
	// data length in front: the client is not reading for one yet.
	want = []byte{0x03, 0x00, 0x01, 'x'}
	if !bytes.Equal(buf.Bytes(), want) {
		t.Errorf("wrote % x, want % x", buf.Bytes(), want)
	}

	// Told once, like any other client.
	if err := client.AnnounceCompression(256); err == nil {
		t.Error("error = nil, want a second announcement refused")
	}

	if err := client.EnableCompression(256); err == nil {
		t.Error("error = nil, want compression refused once it has been announced")
	}

	if err := client.ApplyCompression(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	threshold, enabled := client.compression()
	if !enabled || threshold != 256 {
		t.Errorf("threshold = %d enabled = %t, want 256 and enabled", threshold, enabled)
	}

	buf.Reset()

	if err := client.WritePacket(&clientboundLogin.DisconnectClientboundPacket{Reason: "x"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Now with a data length of zero, for a body left in full.
	want = []byte{0x04, 0x00, 0x00, 0x01, 'x'}
	if !bytes.Equal(buf.Bytes(), want) {
		t.Errorf("wrote % x, want % x", buf.Bytes(), want)
	}

	if err := client.ApplyCompression(); err == nil {
		t.Error("error = nil, want the threshold applied only once")
	}
}

func TestAnnounceCompressionRefusesAThresholdThatIsNotOne(t *testing.T) {
	client, buf := newTestClientOn(types.PhaseLogin, types.ProtocolVersions.MINECRAFT_26_4)

	if err := client.AnnounceCompression(-1); err == nil {
		t.Error("error = nil, want a negative threshold refused")
	}

	if buf.Len() != 0 {
		t.Errorf("wrote % x, want nothing announced", buf.Bytes())
	}
}
