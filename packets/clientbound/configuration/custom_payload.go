package configuration

import (
	"bytes"
	"fmt"
	"github.com/Shonz1/go-void-limbo/streams"
)

// BrandChannel is the channel a server names itself on.
const BrandChannel = "minecraft:brand"

// CustomPayloadClientboundPacket carries a payload on a named channel: the
// channel's identifier, and behind it whatever the channel says the rest of
// the body is.
//
// A limbo has one use for it, which is the server's brand. The client shows
// the brand on its debug screen, and from 26.4 on that screen takes for
// granted there is one: a client on it that was never sent a brand crashes
// the moment the screen is opened. See types.ProtocolVersion.ExpectsServerBrand.
type CustomPayloadClientboundPacket struct {
	Channel string
	Data    []byte
}

// NewBrandPayload is the packet that names the server brand. The payload is
// the brand as a string, length first.
func NewBrandPayload(brand string) (*CustomPayloadClientboundPacket, error) {
	buf := new(bytes.Buffer)
	stream := streams.NewMinecraftStreamFromBuffer(buf)

	if err := stream.WriteString(brand); err != nil {
		return nil, err
	}

	if err := stream.Flush(); err != nil {
		return nil, err
	}

	return &CustomPayloadClientboundPacket{Channel: BrandChannel, Data: buf.Bytes()}, nil
}

func (p *CustomPayloadClientboundPacket) String() string {
	return fmt.Sprintf("CustomPayloadClientboundPacket{Channel:%s Data:%d bytes}", p.Channel, len(p.Data))
}

func (p *CustomPayloadClientboundPacket) Encode(minecraftStream *streams.MinecraftStream) error {
	if err := minecraftStream.WriteString(p.Channel); err != nil {
		return err
	}

	// The payload runs to the end of the body, with no length of its own.
	return minecraftStream.WriteBytes(p.Data)
}
