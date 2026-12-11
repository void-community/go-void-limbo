package login

import (
	"fmt"
	"github.com/Shonz1/go-void-limbo/auth"
	"github.com/Shonz1/go-void-limbo/streams"
	"github.com/Shonz1/go-void-limbo/types"
)

// maxExchangeKeyLength bounds the client's key as the client's own codec
// bounds it. An X25519 key is forty-four bytes in X.509; the bound is the one
// the protocol reads under, loose enough for an encoding with more around the
// key and tight enough that a length off the connection cannot ask for much.
const maxExchangeKeyLength = 384

// KeyServerboundPacket is a 26.4 client's half of the key exchange: its own
// X25519 key, and a digest only an end that derived the same keys from it
// could have produced.
type KeyServerboundPacket struct {
	// PublicKey is the client's key, as X.509 encodes it.
	PublicKey []byte

	// Signature is the integrity digest, which is not length-prefixed: it is
	// always the thirty-two bytes of one HMAC-SHA256.
	Signature []byte
}

// String reports the two fields by length only, as the encryption response
// does: neither is a secret, and neither says anything worth reading.
func (p *KeyServerboundPacket) String() string {
	return fmt.Sprintf("KeyServerboundPacket{PublicKey:%d bytes Signature:%d bytes}", len(p.PublicKey), len(p.Signature))
}

func DecodeKeyServerboundPacket(minecraftStream *streams.MinecraftStream) (types.ServerboundPacket, error) {
	publicKey, err := minecraftStream.ReadByteArray(maxExchangeKeyLength)
	if err != nil {
		return nil, err
	}

	signature, err := minecraftStream.ReadBytes(auth.IntegrityDigestSize)
	if err != nil {
		return nil, err
	}

	return &KeyServerboundPacket{PublicKey: publicKey, Signature: signature}, nil
}
