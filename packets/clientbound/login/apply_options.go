package login

import (
	"fmt"
	"github.com/Shonz1/go-void-limbo/streams"
)

// The options a connection can be told to apply, as bits of one byte. The
// login success carries the same byte for whichever of them start with it.
const (
	ConnectionOptionEncryption  byte = 1
	ConnectionOptionCompression byte = 2
)

// ApplyOptionsClientboundPacket tells a 26.4 client to change how the
// connection is carried, which in the middle of a login means to start
// encrypting it.
//
// It is the last packet this end sends in the clear, and the client's
// acknowledgement is the last one it sends in the clear: the client starts
// decrypting on reading this, answers, and encrypts everything after the
// answer, and the server turns both directions on when the answer arrives.
type ApplyOptionsClientboundPacket struct {
	Options byte
}

func (p *ApplyOptionsClientboundPacket) String() string {
	return fmt.Sprintf("ApplyOptionsClientboundPacket{Options:%d}", p.Options)
}

func (p *ApplyOptionsClientboundPacket) Encode(minecraftStream *streams.MinecraftStream) error {
	return minecraftStream.WriteByte(p.Options)
}
