package configuration

import (
	"bytes"
	"testing"

	"github.com/Shonz1/go-void-limbo/streams"
)

// The channel is a string, and the brand behind it is another: nothing says
// how long the payload is but the frame around the packet.
func TestBrandPayloadEncode(t *testing.T) {
	packet, err := NewBrandPayload("limbo")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	buf := new(bytes.Buffer)
	stream := streams.NewMinecraftStreamFromBuffer(buf)

	if err := packet.Encode(stream); err != nil {
		t.Fatalf("encode error = %v", err)
	}

	if err := stream.Flush(); err != nil {
		t.Fatalf("flush error = %v", err)
	}

	want := append([]byte{0x0F}, "minecraft:brand"...)
	want = append(want, 0x05, 'l', 'i', 'm', 'b', 'o')

	if !bytes.Equal(buf.Bytes(), want) {
		t.Errorf("encoded % x, want % x", buf.Bytes(), want)
	}

	if got, want := packet.String(), "CustomPayloadClientboundPacket{Channel:minecraft:brand Data:6 bytes}"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
}
