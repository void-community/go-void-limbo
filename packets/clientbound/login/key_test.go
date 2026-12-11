package login

import (
	"bytes"
	"github.com/Shonz1/go-void-limbo/streams"
	"testing"
)

func encodeLoginPacket(t *testing.T, packet interface {
	Encode(*streams.MinecraftStream) error
}) []byte {
	t.Helper()

	buf := new(bytes.Buffer)
	stream := streams.NewMinecraftStreamFromBuffer(buf)

	if err := packet.Encode(stream); err != nil {
		t.Fatalf("encode error = %v", err)
	}

	if err := stream.Flush(); err != nil {
		t.Fatalf("flush error = %v", err)
	}

	return buf.Bytes()
}

// The fields go out in the order the client's codec reads them: the salt as a
// plain long, the name, the key behind its length, and the flag.
func TestEncodeKeyClientboundPacket(t *testing.T) {
	packet := &KeyClientboundPacket{
		Salt:               0x0102030405060708,
		ServerId:           "server",
		PublicKey:          []byte{0xAA, 0xBB, 0xCC},
		ShouldAuthenticate: true,
	}

	want := []byte{
		0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, // the salt
		0x06, 's', 'e', 'r', 'v', 'e', 'r', // the server's name
		0x03, 0xAA, 0xBB, 0xCC, // the key
		0x01, // should authenticate
	}

	if got := encodeLoginPacket(t, packet); !bytes.Equal(got, want) {
		t.Errorf("encoded % x, want % x", got, want)
	}
}

func TestKeyClientboundPacketString(t *testing.T) {
	packet := &KeyClientboundPacket{Salt: -5, ServerId: "server", PublicKey: make([]byte, 44), ShouldAuthenticate: true}

	want := "KeyClientboundPacket{Salt:-5 ServerId:server PublicKey:44 bytes ShouldAuthenticate:true}"
	if got := packet.String(); got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
}

// The options are one byte of bits, and encryption is the lowest.
func TestEncodeApplyOptionsClientboundPacket(t *testing.T) {
	tests := []struct {
		name    string
		options byte
		want    []byte
	}{
		{name: "encryption", options: ConnectionOptionEncryption, want: []byte{0x01}},
		{name: "compression", options: ConnectionOptionCompression, want: []byte{0x02}},
		{name: "both", options: ConnectionOptionEncryption | ConnectionOptionCompression, want: []byte{0x03}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := encodeLoginPacket(t, &ApplyOptionsClientboundPacket{Options: test.options}); !bytes.Equal(got, test.want) {
				t.Errorf("encoded % x, want % x", got, test.want)
			}
		})
	}
}

func TestApplyOptionsClientboundPacketString(t *testing.T) {
	want := "ApplyOptionsClientboundPacket{Options:1}"
	if got := (&ApplyOptionsClientboundPacket{Options: ConnectionOptionEncryption}).String(); got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
}
