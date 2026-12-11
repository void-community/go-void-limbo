package login

import (
	"fmt"
	"github.com/Shonz1/go-void-limbo/streams"
)

// KeyClientboundPacket opens the key exchange a 26.4 login is encrypted by. It
// is what the encryption request was to every version before: the first packet
// of a login that is to be checked with Mojang, and the one the client answers
// with its half of the keys.
//
// Nothing is secret in it. The client combines the server's key with one of
// its own, and both ends derive the connection's keys from what that gives
// them and from everything else here, so a field that reached the client
// changed is a login the client's answer does not verify for.
type KeyClientboundPacket struct {
	// Salt is new for every connection, and goes into the keys.
	Salt int64

	// ServerId is the name the server goes by in the exchange, which the keys
	// are derived over as well. The client reads at most twenty characters.
	ServerId string

	// PublicKey is the server's X25519 key, as X.509 encodes it.
	PublicKey []byte

	// ShouldAuthenticate says whether the client should tell Mojang about this
	// join before it answers.
	ShouldAuthenticate bool
}

func (p *KeyClientboundPacket) String() string {
	return fmt.Sprintf("KeyClientboundPacket{Salt:%d ServerId:%s PublicKey:%d bytes ShouldAuthenticate:%t}", p.Salt, p.ServerId, len(p.PublicKey), p.ShouldAuthenticate)
}

func (p *KeyClientboundPacket) Encode(minecraftStream *streams.MinecraftStream) error {
	if err := minecraftStream.WriteLong(p.Salt); err != nil {
		return err
	}

	if err := minecraftStream.WriteString(p.ServerId); err != nil {
		return err
	}

	if err := minecraftStream.WriteByteArray(p.PublicKey); err != nil {
		return err
	}

	return minecraftStream.WriteBoolean(p.ShouldAuthenticate)
}
