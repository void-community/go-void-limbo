package auth

import (
	"crypto/ecdh"
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/x509"
	"encoding/base32"
	"encoding/binary"
	"errors"
	"fmt"
)

// ExchangeServerName is the name this end of a key exchange goes by. It is
// what a vanilla server sends, and it is mixed into every key the exchange
// derives, so the client has to be told the same one the keys were made with.
const ExchangeServerName = "server"

// The sizes the exchange is fixed at: an AES-128 key for each direction of the
// connection, and an HMAC-SHA256 key for each of the two digests.
const (
	streamKeySize    = 16
	signatureKeySize = 32

	// IntegrityDigestSize is the width of the digest the client answers the
	// server's key with: one HMAC-SHA256.
	IntegrityDigestSize = sha256.Size

	// authenticationDigestSize is how much of its HMAC the session server is
	// asked about. Twenty-five bytes is forty characters of base 32, which is
	// what fits where a server hash has always gone.
	authenticationDigestSize = 25
)

// exchangeSalt is the fixed half of the salt the keys are extracted under, in
// front of which goes the salt a connection is sent. It is three longs out of
// the client's own source, spelled here as the bytes they are.
var exchangeSalt = binary.BigEndian.AppendUint64(
	binary.BigEndian.AppendUint64(
		binary.BigEndian.AppendUint64(nil, 3195254534265565831),
		8302438179253405948),
	6794457759077931664)

// digestSeparator goes between every two things a digest is taken over.
const digestSeparator = '+'

// ExchangeKey is the key a server agrees session keys with, from 26.4 on: an
// X25519 key whose public half travels in the key packet and whose private
// half turns the client's own public key into the secret both ends derive
// everything from.
//
// One serves every connection the process takes, as a vanilla server's does
// between its rekeys. What keeps two connections from sharing keys is not the
// server's half but the client's, which is new for every login, and the salt.
type ExchangeKey struct {
	private   *ecdh.PrivateKey
	publicKey []byte
}

// NewExchangeKey generates an exchange key.
func NewExchangeKey() (*ExchangeKey, error) {
	private, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("failed to generate the exchange key: %w", err)
	}

	return newExchangeKey(private)
}

func newExchangeKey(private *ecdh.PrivateKey) (*ExchangeKey, error) {
	// The client reads the key as an X.509 subject public key info, the same
	// encoding the RSA key before it travelled in.
	publicKey, err := x509.MarshalPKIXPublicKey(private.PublicKey())
	if err != nil {
		return nil, fmt.Errorf("failed to encode the exchange key: %w", err)
	}

	return &ExchangeKey{private: private, publicKey: publicKey}, nil
}

// PublicKey is the encoded public half, as the key packet carries it and as
// the digests are taken over it. The slice is shared by every connection and
// must not be modified.
func (k *ExchangeKey) PublicKey() []byte {
	return k.publicKey
}

// NewExchangeSalt returns the salt one connection's keys are derived under. It
// is what makes the keys of two logins differ even if both halves of the
// exchange were somehow the same, so it is new for every connection.
func NewExchangeSalt() (int64, error) {
	var salt [8]byte
	if _, err := rand.Read(salt[:]); err != nil {
		return 0, fmt.Errorf("failed to generate a salt: %w", err)
	}

	return int64(binary.BigEndian.Uint64(salt[:])), nil
}

// SessionKeys is everything one key exchange derives: a cipher key for each
// direction of the connection, and the two keys the digests are signed with.
type SessionKeys struct {
	protocol     int32
	salt         int64
	authenticate bool

	clientName string

	// serverKey and clientKey are the two public keys as X.509 encodes them,
	// which is the form the digests are taken over.
	serverKey []byte
	clientKey []byte

	serverToClient []byte
	clientToServer []byte
	authentication []byte
	integrity      []byte
}

// SessionKeys derives the keys of one login from the client's half of the
// exchange.
//
// The two ends are named A and B, the server being A, and everything is
// derived from the X25519 secret by HKDF-SHA256: extracted under the
// connection's salt and the fixed one, then expanded once per key under a
// label that names what the key is for and who the two ends are. The cipher
// keys also name the protocol version, so a key derived for one version is
// worth nothing on another.
//
// protocol, salt and authenticate are what the key packet said and clientName
// is the name the client logged in under: the client derived its keys from
// its own copy of each, so a value that differs is a digest that does not
// match rather than an error here.
func (k *ExchangeKey) SessionKeys(protocol int32, salt int64, authenticate bool, clientName string, clientKey []byte) (*SessionKeys, error) {
	public, encoded, err := parseExchangeKey(clientKey)
	if err != nil {
		return nil, fmt.Errorf("the client key: %w", err)
	}

	return k.derive(public, protocol, salt, authenticate, clientName, k.publicKey, encoded)
}

// SessionKeysAsClient derives the same keys from the other end: this key is
// the client's, and serverKey is what the key packet carried. It is for
// whatever plays a client against this server -- the tests, and the load
// test's bots -- and is the same derivation, since the two ends differ only
// in whose private key meets whose public one.
func (k *ExchangeKey) SessionKeysAsClient(protocol int32, salt int64, authenticate bool, clientName string, serverKey []byte) (*SessionKeys, error) {
	public, encoded, err := parseExchangeKey(serverKey)
	if err != nil {
		return nil, fmt.Errorf("the server key: %w", err)
	}

	return k.derive(public, protocol, salt, authenticate, clientName, encoded, k.publicKey)
}

// parseExchangeKey reads an X25519 key out of its X.509 encoding, and hands
// back the encoding this end would give it. The digests are taken over that
// one, which is what the client's own key object hands back, rather than over
// whatever bytes arrived.
func parseExchangeKey(encoded []byte) (*ecdh.PublicKey, []byte, error) {
	parsed, err := x509.ParsePKIXPublicKey(encoded)
	if err != nil {
		return nil, nil, fmt.Errorf("malformed: %w", err)
	}

	public, ok := parsed.(*ecdh.PublicKey)
	if !ok || public.Curve() != ecdh.X25519() {
		return nil, nil, errors.New("not an X25519 key")
	}

	canonical, err := x509.MarshalPKIXPublicKey(public)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to encode: %w", err)
	}

	return public, canonical, nil
}

func (k *ExchangeKey) derive(peer *ecdh.PublicKey, protocol int32, salt int64, authenticate bool, clientName string, serverKey, clientKey []byte) (*SessionKeys, error) {
	secret, err := k.private.ECDH(peer)
	if err != nil {
		return nil, fmt.Errorf("failed to agree on a secret: %w", err)
	}

	extracted, err := hkdf.Extract(sha256.New, secret, append(binary.BigEndian.AppendUint64(nil, uint64(salt)), exchangeSalt...))
	if err != nil {
		return nil, fmt.Errorf("failed to extract the session keys: %w", err)
	}

	ends := fmt.Sprintf("a=%s;b=%s", ExchangeServerName, clientName)
	connection := fmt.Sprintf("%s;protocol=%d", ends, protocol)

	keys := &SessionKeys{
		protocol:     protocol,
		salt:         salt,
		authenticate: authenticate,
		clientName:   clientName,
		serverKey:    serverKey,
		clientKey:    clientKey,
	}

	for _, key := range []struct {
		into  *[]byte
		label string
		size  int
	}{
		{&keys.serverToClient, "a_to_b;" + connection, streamKeySize},
		{&keys.clientToServer, "b_to_a;" + connection, streamKeySize},
		{&keys.authentication, "authenticate;" + ends, signatureKeySize},
		{&keys.integrity, "verify;" + ends, signatureKeySize},
	} {
		*key.into, err = hkdf.Expand(sha256.New, extracted, key.label, key.size)
		if err != nil {
			return nil, fmt.Errorf("failed to derive the session keys: %w", err)
		}
	}

	return keys, nil
}

// ServerToClientKey and ClientToServerKey are the AES keys the two directions
// of the connection are encrypted under.
func (s *SessionKeys) ServerToClientKey() []byte { return s.serverToClient }
func (s *SessionKeys) ClientToServerKey() []byte { return s.clientToServer }

// IntegrityDigest is what the client sends back with its key: an HMAC over
// everything the two ends were supposed to agree on, under a key only the two
// of them can derive. A digest that matches is a client that holds the secret
// and was told the same protocol, salt, names and keys this end used, which is
// what a verify token coming back used to prove.
func (s *SessionKeys) IntegrityDigest() []byte {
	mac := hmac.New(sha256.New, s.integrity)

	mac.Write(binary.BigEndian.AppendUint32(nil, uint32(s.protocol)))
	mac.Write([]byte{digestSeparator})
	mac.Write(binary.BigEndian.AppendUint64(nil, uint64(s.salt)))
	mac.Write([]byte{digestSeparator})

	// Whether the login is to be authenticated, as the client's own digest
	// spells it: one for yes and two for no.
	if s.authenticate {
		mac.Write([]byte{1})
	} else {
		mac.Write([]byte{2})
	}

	mac.Write([]byte{digestSeparator})
	mac.Write([]byte(ExchangeServerName))
	mac.Write([]byte{digestSeparator})
	mac.Write(s.serverKey)
	mac.Write([]byte{digestSeparator})
	mac.Write([]byte(s.clientName))
	mac.Write([]byte{digestSeparator})
	mac.Write(s.clientKey)

	return mac.Sum(nil)
}

// VerifyIntegrity reports whether digest is the one these keys produce.
func (s *SessionKeys) VerifyIntegrity(digest []byte) bool {
	return subtle.ConstantTimeCompare(s.IntegrityDigest(), digest) == 1
}

// AuthenticationDigest is the name this login goes by at the session server,
// in the place the server hash of an older login goes: the client told Mojang
// it was joining under it before it answered with its key, and the server asks
// Mojang about the same one. It is an HMAC over the two public keys, cut to
// twenty-five bytes and spelled in base 32's extended hex alphabet.
func (s *SessionKeys) AuthenticationDigest() string {
	mac := hmac.New(sha256.New, s.authentication)

	mac.Write(s.serverKey)
	mac.Write([]byte{digestSeparator})
	mac.Write(s.clientKey)

	return base32.HexEncoding.EncodeToString(mac.Sum(nil)[:authenticationDigestSize])
}

// InitializationVectors are what the two ciphers start from. Neither is sent:
// both ends draw them, the server's direction first, from the generator Java
// seeds with the hash of the integrity digest, so they are as agreed as the
// digest is.
func (s *SessionKeys) InitializationVectors() (serverToClient, clientToServer []byte) {
	random := newJavaRandom(int64(javaBytesHash(s.IntegrityDigest())))

	serverToClient = make([]byte, streamKeySize)
	clientToServer = make([]byte, streamKeySize)

	random.nextBytes(serverToClient)
	random.nextBytes(clientToServer)

	return serverToClient, clientToServer
}

// javaBytesHash is java.util.Arrays.hashCode over bytes: thirty-one times the
// hash so far plus the next byte, read as signed, starting from one and
// wrapping at thirty-two bits.
func javaBytesHash(bytes []byte) int32 {
	hash := int32(1)
	for _, b := range bytes {
		hash = 31*hash + int32(int8(b))
	}

	return hash
}

// javaRandom is java.util.Random, which is a linear congruential generator
// over forty-eight bits. It is here because the initialization vectors are
// whatever that generator produces, and nothing else produces the same.
type javaRandom struct {
	seed uint64
}

const (
	javaRandomMultiplier = 0x5DEECE66D
	javaRandomIncrement  = 0xB
	javaRandomMask       = 1<<48 - 1
)

func newJavaRandom(seed int64) *javaRandom {
	return &javaRandom{seed: (uint64(seed) ^ javaRandomMultiplier) & javaRandomMask}
}

// nextInt is the top thirty-two of the forty-eight bits, after a step.
func (r *javaRandom) nextInt() int32 {
	r.seed = (r.seed*javaRandomMultiplier + javaRandomIncrement) & javaRandomMask

	return int32(r.seed >> 16)
}

// nextBytes fills bytes four at a time from one int, lowest byte first.
func (r *javaRandom) nextBytes(bytes []byte) {
	for i := 0; i < len(bytes); {
		for value, n := r.nextInt(), 0; n < 4 && i < len(bytes); n++ {
			bytes[i] = byte(value)
			value >>= 8
			i++
		}
	}
}
