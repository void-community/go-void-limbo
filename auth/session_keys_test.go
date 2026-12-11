package auth

import (
	"bytes"
	"crypto/ecdh"
	"encoding/hex"
	"testing"
)

// The vectors below were produced by the 26.4 client's own classes --
// SessionKeyExchange, SessionKeys and StreamCryptoUtils -- run over a key pair
// generated for the purpose, with both ends of the exchange played and checked
// against each other there. They are what says the keys derived here are the
// keys a client derives.
const (
	vectorProtocol   = 778
	vectorSalt       = int64(-8134792145558031407)
	vectorClientName = "Steve_26"

	// The server's X25519 private key, the last thirty-two bytes of its PKCS #8
	// encoding, and its public key as X.509 encodes it.
	vectorServerPrivate = "829a02abb52279eb64592277a264f6fc2a03a04cb37fd494cd137d35a6bc6d55"
	vectorServerPublic  = "302a300506032b656e03210049942492d492cbae59b1f43c931b65d0b805cfccdf54d74cf633020b730f1551"
)

var exchangeVectors = []struct {
	name         string
	authenticate bool

	clientPublic         string
	integrity            string
	authenticationDigest string
	serverToClientKey    string
	clientToServerKey    string
	serverToClientIv     string
	clientToServerIv     string
}{
	{
		name:                 "authenticated",
		authenticate:         true,
		clientPublic:         "302a300506032b656e0321003e8ccbb1434528fdfd64f19927fee05dbf2c779629af25e9e47adbb796b42603",
		integrity:            "a035a0a67ebc6b6954440f6686de9b83d8b02d3a98eacfb2970ac8f2f615f88c",
		authenticationDigest: "UFERQJ7RTUPEACD6M688R0LC252JNH2GENPJRPBQ",
		serverToClientKey:    "7df4be8afd29198becc3a19e4c4facd8",
		clientToServerKey:    "48f5da2114946619a7deb78e46ea9164",
		serverToClientIv:     "923fc37172afb1ed4da3b9be0a9bf050",
		clientToServerIv:     "783c3569776fea1805636fd43275953b",
	},
	{
		name:                 "unauthenticated",
		authenticate:         false,
		clientPublic:         "302a300506032b656e03210089766b55fde7c1c484d9924d97158b04762f008d09df2c81433fe9ab16c2bc47",
		integrity:            "85233669420d888a64da99e7a5489f9d67600f14656ae95bee0e5bf9dd21f084",
		authenticationDigest: "P80M6GL5C01P2VSFR6SO3PVIAT43PS06HJ6AQQFV",
		serverToClientKey:    "8b53cb11c3f93a6b3997470c6e41a632",
		clientToServerKey:    "a78ba8bb0979e558f17422939f6de18f",
		serverToClientIv:     "1a8b22155810be3b53cdb30cee76092b",
		clientToServerIv:     "185dee2f67a4a9c265811ca926846829",
	},
}

func mustHex(t *testing.T, text string) []byte {
	t.Helper()

	decoded, err := hex.DecodeString(text)
	if err != nil {
		t.Fatalf("bad hex %q: %v", text, err)
	}

	return decoded
}

func vectorExchangeKey(t *testing.T) *ExchangeKey {
	t.Helper()

	private, err := ecdh.X25519().NewPrivateKey(mustHex(t, vectorServerPrivate))
	if err != nil {
		t.Fatalf("NewPrivateKey: %v", err)
	}

	key, err := newExchangeKey(private)
	if err != nil {
		t.Fatalf("newExchangeKey: %v", err)
	}

	return key
}

func TestExchangeKeyIsEncodedAsTheClientReadsIt(t *testing.T) {
	key := vectorExchangeKey(t)

	if got := hex.EncodeToString(key.PublicKey()); got != vectorServerPublic {
		t.Errorf("PublicKey = %s, want %s", got, vectorServerPublic)
	}
}

func TestSessionKeysMatchTheClientsOwn(t *testing.T) {
	key := vectorExchangeKey(t)

	for _, vector := range exchangeVectors {
		t.Run(vector.name, func(t *testing.T) {
			keys, err := key.SessionKeys(vectorProtocol, vectorSalt, vector.authenticate, vectorClientName, mustHex(t, vector.clientPublic))
			if err != nil {
				t.Fatalf("SessionKeys: %v", err)
			}

			if got := hex.EncodeToString(keys.IntegrityDigest()); got != vector.integrity {
				t.Errorf("IntegrityDigest = %s, want %s", got, vector.integrity)
			}

			if !keys.VerifyIntegrity(mustHex(t, vector.integrity)) {
				t.Error("VerifyIntegrity refused the client's own digest")
			}

			if got := keys.AuthenticationDigest(); got != vector.authenticationDigest {
				t.Errorf("AuthenticationDigest = %s, want %s", got, vector.authenticationDigest)
			}

			if got := hex.EncodeToString(keys.ServerToClientKey()); got != vector.serverToClientKey {
				t.Errorf("ServerToClientKey = %s, want %s", got, vector.serverToClientKey)
			}

			if got := hex.EncodeToString(keys.ClientToServerKey()); got != vector.clientToServerKey {
				t.Errorf("ClientToServerKey = %s, want %s", got, vector.clientToServerKey)
			}

			serverToClient, clientToServer := keys.InitializationVectors()

			if got := hex.EncodeToString(serverToClient); got != vector.serverToClientIv {
				t.Errorf("server to client iv = %s, want %s", got, vector.serverToClientIv)
			}

			if got := hex.EncodeToString(clientToServer); got != vector.clientToServerIv {
				t.Errorf("client to server iv = %s, want %s", got, vector.clientToServerIv)
			}
		})
	}
}

// Everything the two ends were told is in the digest, so a server that
// derived its keys from anything else is a server the digest does not match.
func TestIntegrityDigestCoversWhatBothEndsWereTold(t *testing.T) {
	key := vectorExchangeKey(t)
	vector := exchangeVectors[0]
	digest := mustHex(t, vector.integrity)

	for name, derive := range map[string]func() (*SessionKeys, error){
		"another protocol": func() (*SessionKeys, error) {
			return key.SessionKeys(vectorProtocol-1, vectorSalt, true, vectorClientName, mustHex(t, vector.clientPublic))
		},
		"another salt": func() (*SessionKeys, error) {
			return key.SessionKeys(vectorProtocol, vectorSalt+1, true, vectorClientName, mustHex(t, vector.clientPublic))
		},
		"no authentication": func() (*SessionKeys, error) {
			return key.SessionKeys(vectorProtocol, vectorSalt, false, vectorClientName, mustHex(t, vector.clientPublic))
		},
		"another name": func() (*SessionKeys, error) {
			return key.SessionKeys(vectorProtocol, vectorSalt, true, "Alex_26", mustHex(t, vector.clientPublic))
		},
		"another client key": func() (*SessionKeys, error) {
			return key.SessionKeys(vectorProtocol, vectorSalt, true, vectorClientName, mustHex(t, exchangeVectors[1].clientPublic))
		},
	} {
		t.Run(name, func(t *testing.T) {
			keys, err := derive()
			if err != nil {
				t.Fatalf("SessionKeys: %v", err)
			}

			if keys.VerifyIntegrity(digest) {
				t.Error("VerifyIntegrity accepted a digest taken over something else")
			}
		})
	}
}

func TestSessionKeysRefuseAKeyThatIsNotX25519(t *testing.T) {
	key := vectorExchangeKey(t)

	rsa, err := NewKeyPair()
	if err != nil {
		t.Fatalf("NewKeyPair: %v", err)
	}

	for name, clientKey := range map[string][]byte{
		"an RSA key": rsa.PublicKey(),
		"noise":      bytes.Repeat([]byte{0x30}, 44),
		"nothing":    nil,
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := key.SessionKeys(vectorProtocol, vectorSalt, true, vectorClientName, clientKey); err == nil {
				t.Error("SessionKeys accepted it")
			}
		})
	}
}

func TestNewExchangeKeyAndSaltAreNewEachTime(t *testing.T) {
	first, err := NewExchangeKey()
	if err != nil {
		t.Fatalf("NewExchangeKey: %v", err)
	}

	second, err := NewExchangeKey()
	if err != nil {
		t.Fatalf("NewExchangeKey: %v", err)
	}

	if bytes.Equal(first.PublicKey(), second.PublicKey()) {
		t.Error("two exchange keys share a public key")
	}

	if len(first.PublicKey()) != 44 {
		t.Errorf("public key is %d bytes, want the 44 of an X.509 X25519 key", len(first.PublicKey()))
	}

	one, err := NewExchangeSalt()
	if err != nil {
		t.Fatalf("NewExchangeSalt: %v", err)
	}

	two, err := NewExchangeSalt()
	if err != nil {
		t.Fatalf("NewExchangeSalt: %v", err)
	}

	if one == two {
		t.Error("two salts are the same")
	}
}

// Whatever plays the client derives what the server does, which is the whole
// of what an exchange is for.
func TestSessionKeysAsClientAgreeWithTheServers(t *testing.T) {
	server := vectorExchangeKey(t)

	client, err := NewExchangeKey()
	if err != nil {
		t.Fatalf("NewExchangeKey: %v", err)
	}

	fromServer, err := server.SessionKeys(vectorProtocol, vectorSalt, true, vectorClientName, client.PublicKey())
	if err != nil {
		t.Fatalf("SessionKeys: %v", err)
	}

	fromClient, err := client.SessionKeysAsClient(vectorProtocol, vectorSalt, true, vectorClientName, server.PublicKey())
	if err != nil {
		t.Fatalf("SessionKeysAsClient: %v", err)
	}

	if !fromServer.VerifyIntegrity(fromClient.IntegrityDigest()) {
		t.Error("the server refused the client's integrity digest")
	}

	if fromServer.AuthenticationDigest() != fromClient.AuthenticationDigest() {
		t.Errorf("authentication digests differ: %s and %s", fromServer.AuthenticationDigest(), fromClient.AuthenticationDigest())
	}

	if !bytes.Equal(fromServer.ServerToClientKey(), fromClient.ServerToClientKey()) || !bytes.Equal(fromServer.ClientToServerKey(), fromClient.ClientToServerKey()) {
		t.Error("the two ends derived different cipher keys")
	}

	if bytes.Equal(fromServer.ServerToClientKey(), fromServer.ClientToServerKey()) {
		t.Error("the two directions share a key")
	}
}
