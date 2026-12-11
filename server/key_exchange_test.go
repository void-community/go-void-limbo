package server

import (
	"bytes"
	"net"
	"slices"
	"testing"
	"time"

	"github.com/Shonz1/go-void-limbo/auth"
	"github.com/Shonz1/go-void-limbo/client"
	"github.com/Shonz1/go-void-limbo/gamedata"
	"github.com/Shonz1/go-void-limbo/internal/testutil"
	"github.com/Shonz1/go-void-limbo/protocol"
	"github.com/Shonz1/go-void-limbo/streams"
	"github.com/Shonz1/go-void-limbo/types"
)

// The play phase packet ids of a join at 26.4, each one above 26.3's.
const (
	gameEventId26_4        = 0x28
	playLoginId26_4        = 0x33
	playerInfoUpdateId26_4 = 0x48
	playerPositionId26_4   = 0x4A
)

// The whole of a 26.4 login through the real server, with the far end doing
// what the client does at each step: the key exchange in the clear, the
// cipher from the acknowledgement on, the threshold noted and the login
// success still framed the plain way, and compression only once that is
// acknowledged. Every packet after a switch is read through it, so a switch
// this end made a packet early or late is a packet the peer cannot read.
func TestA26_4LoginExchangesKeysBeforeItEncryptsAndCompressesAfterItSucceeds(t *testing.T) {
	signature := "a signature"
	authenticated := types.GameProfile{
		Uuid:       "069a79f4-44e9-4726-a5be-fca90e38aaf5",
		Username:   "Notch",
		Properties: []types.ProfileProperty{{Name: "textures", Value: "a base64 blob", Signature: &signature}},
	}

	sessionServer := &testutil.FakeSessionServer{Profile: authenticated}

	gameData, err := gamedata.NewDefaultProvider()
	if err != nil {
		t.Fatalf("building the game data: %v", err)
	}

	srv := New(Config{
		PacketRegistry:    protocol.NewDefaultRegistry(gameData),
		GameData:          gameData,
		KeyPair:           testutil.KeyPair(),
		ExchangeKey:       testutil.ExchangeKey(),
		SessionServer:     sessionServer,
		EncryptionEnabled: true,
	})

	conn, clientConn := net.Pipe()

	t.Cleanup(func() {
		conn.Close()
		clientConn.Close()
	})

	if err := clientConn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	go srv.handleConnection(conn)

	peer := &testutil.LoginPeer{T: t, Conn: clientConn}

	sendHandshake(t, peer, "localhost", types.ProtocolVersions.MINECRAFT_26_4.ID, int32(types.PhaseLogin))
	sendLoginStart(t, peer, "notch")

	// The key packet, under the id the encryption request has further down.
	packetId, key := readPacketId(t, peer)
	if packetId != 0x01 {
		t.Fatalf("packet id = %#02x, want the login phase's key packet %#02x", packetId, 0x01)
	}

	salt, err := key.ReadLong()
	if err != nil {
		t.Fatalf("reading the salt: %v", err)
	}

	serverId, err := key.ReadString()
	if err != nil {
		t.Fatalf("reading the server id: %v", err)
	}

	if serverId != auth.ExchangeServerName {
		t.Errorf("server id = %q, want %q", serverId, auth.ExchangeServerName)
	}

	serverKey, err := key.ReadByteArray(1024)
	if err != nil {
		t.Fatalf("reading the server key: %v", err)
	}

	if !bytes.Equal(serverKey, testutil.ExchangeKey().PublicKey()) {
		t.Errorf("server key = % x, want the server's exchange key", serverKey)
	}

	if shouldAuthenticate, err := key.ReadBoolean(); err != nil || !shouldAuthenticate {
		t.Errorf("should authenticate = %t err = %v, want the client told to join with Mojang", shouldAuthenticate, err)
	}

	// The client's answer: its own key behind a length, and the digest bare.
	clientKey, keys := testutil.JoinExchange(t, types.ProtocolVersions.MINECRAFT_26_4.ID, salt, "notch", serverKey)

	answer := new(bytes.Buffer)
	answerStream := streams.NewMinecraftStreamFromBuffer(answer)

	for _, write := range []func() error{
		func() error { return answerStream.WriteVarInt(0x01) },
		func() error { return answerStream.WriteByteArray(clientKey) },
		func() error { return answerStream.WriteBytes(keys.IntegrityDigest()) },
		answerStream.Flush,
	} {
		if err := write(); err != nil {
			t.Fatalf("building the key packet: %v", err)
		}
	}

	peer.WritePacket(answer.Bytes())

	// Apply options, still in the clear, telling the client to encrypt.
	packetId, apply := readPacketId(t, peer)
	if packetId != 0x06 {
		t.Fatalf("packet id = %#02x, want the login phase's apply options %#02x", packetId, 0x06)
	}

	if options, err := apply.ReadByte(); err != nil || options != 0x01 {
		t.Fatalf("options = %#02x err = %v, want encryption alone", options, err)
	}

	// Mojang was asked before the client was told to go on, under the name the
	// client logged in with and the digest it would have joined under.
	if !slices.Equal(sessionServer.Usernames, []string{"notch"}) || !slices.Equal(sessionServer.Hashes, []string{keys.AuthenticationDigest()}) {
		t.Errorf("asked about %v under %v, want notch under %q", sessionServer.Usernames, sessionServer.Hashes, keys.AuthenticationDigest())
	}

	// Options applied, the last packet the client sends in the clear.
	peer.WritePacket([]byte{0x05})
	peer.EncryptWithKeys(keys)

	// The threshold, which a 26.4 client only notes.
	packetId, setCompression := readPacketId(t, peer)
	if packetId != 0x03 {
		t.Fatalf("packet id = %#02x, want the login phase's set compression %#02x", packetId, 0x03)
	}

	if threshold, err := setCompression.ReadVarInt(); err != nil || threshold != 256 {
		t.Errorf("threshold = %d err = %v, want %d", threshold, err, 256)
	}

	// The login success, framed the plain way and naming compression as what
	// starts once it is acknowledged.
	uuid, username, properties := readLoginSuccess(t, peer)

	if uuid != authenticated.Uuid || username != authenticated.Username || properties != 1 {
		t.Errorf("login success carries %q, %q and %d properties, want the authenticated %q, %q and one", uuid, username, properties, authenticated.Uuid, authenticated.Username)
	}

	// Login acknowledged, the last packet framed the plain way in either
	// direction.
	peer.WritePacket([]byte{0x03})
	peer.Compressed = true

	// The brand opens the configuration phase, and finish configuration ends
	// it, with the registries and the tags in between.
	packetId, brand := readPacketId(t, peer)
	if packetId != 0x01 {
		t.Fatalf("packet id = %#02x, want the configuration phase's custom payload %#02x", packetId, 0x01)
	}

	if channel, err := brand.ReadString(); err != nil || channel != "minecraft:brand" {
		t.Errorf("channel = %q err = %v, want the brand", channel, err)
	}

	registries := 0

	for {
		packetId, _ := readPacketId(t, peer)
		if packetId == 0x03 {
			break
		}

		registries++
	}

	// The thirty-four registries and the tags behind them.
	if registries != 34+1 {
		t.Errorf("read %d packets between the brand and finish configuration, want %d", registries, 34+1)
	}

	peer.WritePacket([]byte{0x03})

	for _, want := range []types.PacketId{playLoginId26_4, playerPositionId26_4, playerInfoUpdateId26_4, gameEventId26_4} {
		if packetId, _ := readPacketId(t, peer); packetId != want {
			t.Fatalf("join packet id = %#02x, want %#02x", packetId, want)
		}
	}
}

// A client that answers a key packet with a digest of its own invention is
// told nothing more: Mojang is not asked, and an acknowledgement of an apply
// options packet it was never sent does not finish its login.
func TestA26_4LoginWithADigestThatDoesNotMatchGoesNoFurther(t *testing.T) {
	sessionServer := &testutil.FakeSessionServer{Profile: types.GameProfile{Uuid: "069a79f4-44e9-4726-a5be-fca90e38aaf5", Username: "Notch"}}

	srv := &Server{
		packetRegistry:    protocol.NewDefaultRegistry(nil),
		keyPair:           testutil.KeyPair(),
		exchangeKey:       testutil.ExchangeKey(),
		sessionServer:     sessionServer,
		encryptionEnabled: true,
	}

	conn, clientConn := net.Pipe()

	t.Cleanup(func() {
		conn.Close()
		clientConn.Close()
	})

	if err := clientConn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	go srv.handleConnection(conn)

	peer := &testutil.LoginPeer{T: t, Conn: clientConn}

	sendHandshake(t, peer, "localhost", types.ProtocolVersions.MINECRAFT_26_4.ID, int32(types.PhaseLogin))
	sendLoginStart(t, peer, "notch")

	if packetId, _ := readPacketId(t, peer); packetId != 0x01 {
		t.Fatalf("packet id = %#02x, want the login phase's key packet %#02x", packetId, 0x01)
	}

	// A real key, and thirty-two bytes that are no digest of anything.
	clientKey, _ := testutil.JoinExchange(t, types.ProtocolVersions.MINECRAFT_26_4.ID, 0, "notch", testutil.ExchangeKey().PublicKey())

	answer := append([]byte{0x01, byte(len(clientKey))}, clientKey...)
	answer = append(answer, bytes.Repeat([]byte{0x5A}, 32)...)

	peer.WritePacket(answer)

	// Options applied and then login acknowledged, neither of which this
	// login earned.
	peer.WritePacket([]byte{0x05})
	peer.WritePacket([]byte{0x03})

	// Nothing is written back to any of the three: not an apply options
	// packet, not a login success, not a registry. A read that runs out its
	// deadline is the proof of that.
	if err := clientConn.SetReadDeadline(time.Now().Add(200 * time.Millisecond)); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if n, err := clientConn.Read(make([]byte, 1)); err == nil {
		t.Errorf("the server wrote %d bytes back, want a refused exchange answered with nothing", n)
	}

	if len(sessionServer.Usernames) != 0 {
		t.Errorf("asked the session server about %v, want a login whose digest does not match never asked about", sessionServer.Usernames)
	}
}

// A client that is asked for its secret and answers with a login
// acknowledgement instead has acknowledged nothing. It used to be moved on to
// configuration and into the world under the name it claimed, without Mojang
// ever being asked; now it is sent nothing and stays where it was.
func TestALoginAcknowledgedInPlaceOfAnAnswerGoesNoFurther(t *testing.T) {
	gameData, err := gamedata.NewDefaultProvider()
	if err != nil {
		t.Fatalf("building the game data: %v", err)
	}

	for _, version := range []types.ProtocolVersion{types.ProtocolVersions.MINECRAFT_26_4, types.ProtocolVersions.MINECRAFT_26_3, types.ProtocolVersions.MINECRAFT_1_20_2} {
		t.Run(version.Names[0], func(t *testing.T) {
			sessionServer := &testutil.FakeSessionServer{Profile: types.GameProfile{Uuid: "069a79f4-44e9-4726-a5be-fca90e38aaf5", Username: "Notch"}}

			srv := New(Config{
				PacketRegistry:    protocol.NewDefaultRegistry(gameData),
				GameData:          gameData,
				KeyPair:           testutil.KeyPair(),
				ExchangeKey:       testutil.ExchangeKey(),
				SessionServer:     sessionServer,
				EncryptionEnabled: true,
			})

			conn, clientConn := net.Pipe()

			t.Cleanup(func() {
				conn.Close()
				clientConn.Close()
			})

			if err := clientConn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			go srv.handleConnection(conn)

			peer := &testutil.LoginPeer{T: t, Conn: clientConn}

			sendHandshake(t, peer, "localhost", version.ID, int32(types.PhaseLogin))
			sendLoginStart(t, peer, "Notch")

			// The encryption request, or the key packet where 26.4 has one.
			if packetId, _ := readPacketId(t, peer); packetId != 0x01 {
				t.Fatalf("packet id = %#02x, want the request for encryption %#02x", packetId, 0x01)
			}

			// Login acknowledged, with nothing answered.
			peer.WritePacket([]byte{0x03})

			if err := clientConn.SetReadDeadline(time.Now().Add(200 * time.Millisecond)); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if n, err := clientConn.Read(make([]byte, 1)); err == nil {
				t.Errorf("the server wrote %d bytes back, want a login nobody vouched for sent nothing", n)
			}

			if len(sessionServer.Usernames) != 0 {
				t.Errorf("asked the session server about %v, want it never asked", sessionServer.Usernames)
			}
		})
	}
}

// A client that is vouched for under its own name and then sends a second
// login start under someone else's finishes the login as who Mojang said it
// was, not as who it then claimed to be.
func TestASecondLoginStartCannotRenameAnAuthenticatedLogin(t *testing.T) {
	authenticated := types.GameProfile{Uuid: "069a79f4-44e9-4726-a5be-fca90e38aaf5", Username: "Notch"}
	sessionServer := &testutil.FakeSessionServer{Profile: authenticated}

	srv := &Server{
		packetRegistry:    protocol.NewDefaultRegistry(nil),
		keyPair:           testutil.KeyPair(),
		exchangeKey:       testutil.ExchangeKey(),
		sessionServer:     sessionServer,
		encryptionEnabled: true,
	}

	conn, clientConn := net.Pipe()

	t.Cleanup(func() {
		conn.Close()
		clientConn.Close()
	})

	if err := clientConn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	go srv.handleConnection(conn)

	peer := &testutil.LoginPeer{T: t, Conn: clientConn}

	sendHandshake(t, peer, "localhost", types.ProtocolVersions.MINECRAFT_26_4.ID, int32(types.PhaseLogin))
	sendLoginStart(t, peer, "notch")

	_, key := readPacketId(t, peer)

	salt, err := key.ReadLong()
	if err != nil {
		t.Fatalf("reading the salt: %v", err)
	}

	if _, err := key.ReadString(); err != nil {
		t.Fatalf("reading the server id: %v", err)
	}

	serverKey, err := key.ReadByteArray(1024)
	if err != nil {
		t.Fatalf("reading the server key: %v", err)
	}

	clientKey, keys := testutil.JoinExchange(t, types.ProtocolVersions.MINECRAFT_26_4.ID, salt, "notch", serverKey)

	answer := append([]byte{0x01, byte(len(clientKey))}, clientKey...)
	peer.WritePacket(append(answer, keys.IntegrityDigest()...))

	if packetId, _ := readPacketId(t, peer); packetId != 0x06 {
		t.Fatalf("packet id = %#02x, want apply options %#02x", packetId, 0x06)
	}

	// The second claim, then the acknowledgement that finishes the login.
	sendLoginStart(t, peer, "Herobrine")
	peer.WritePacket([]byte{0x05})
	peer.EncryptWithKeys(keys)

	if packetId, _ := readPacketId(t, peer); packetId != 0x03 {
		t.Fatalf("packet id = %#02x, want set compression %#02x", packetId, 0x03)
	}

	uuid, username, _ := readLoginSuccess(t, peer)

	if uuid != authenticated.Uuid || username != authenticated.Username {
		t.Errorf("the login finished as %q (%s), want the authenticated %q (%s)", username, uuid, authenticated.Username, authenticated.Uuid)
	}
}

// The same between the login success and its acknowledgement, on a version
// either side of the key exchange: the name the world is told is the one the
// login succeeded under.
func TestASecondLoginStartAfterTheLoginSucceededIsRefused(t *testing.T) {
	for _, version := range []types.ProtocolVersion{types.ProtocolVersions.MINECRAFT_26_4, types.ProtocolVersions.MINECRAFT_26_3} {
		t.Run(version.Names[0], func(t *testing.T) {
			conn, clientConn := net.Pipe()

			t.Cleanup(func() {
				conn.Close()
				clientConn.Close()
			})

			if err := clientConn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			accepted := client.New(conn, client.Config{
				PacketRegistry: protocol.NewDefaultRegistry(nil),
				KeyPair:        testutil.KeyPair(),
				SessionServer:  &testutil.FakeSessionServer{},
				Status:         new(status),
			})

			done := make(chan struct{})

			go func() {
				defer close(done)

				accepted.Run(nil)
			}()

			peer := &testutil.LoginPeer{T: t, Conn: clientConn}

			sendHandshake(t, peer, "localhost", version.ID, int32(types.PhaseLogin))
			sendLoginStart(t, peer, "Notch")

			if packetId, _ := readPacketId(t, peer); packetId != 0x03 {
				t.Fatalf("packet id = %#02x, want set compression %#02x", packetId, 0x03)
			}

			// A 26.3 client frames for the threshold from here; a 26.4 one
			// not until it has acknowledged the success.
			peer.Compressed = !version.DefersCompression()

			readLoginSuccess(t, peer)
			sendLoginStart(t, peer, "Herobrine")

			clientConn.Close()
			<-done

			if got := accepted.Profile().Username; got != "Notch" {
				t.Errorf("the connection's profile is now %q, want the one the login succeeded under", got)
			}
		})
	}
}
