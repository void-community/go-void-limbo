package login

import (
	"bytes"
	"github.com/Shonz1/go-void-limbo/streams"
	"testing"
)

// The key is behind a length and the signature is not: it is always the
// thirty-two bytes of one digest, and whatever follows the key is read as it.
func TestDecodeKeyServerboundPacket(t *testing.T) {
	signature := bytes.Repeat([]byte{0x5A}, 32)
	body := append([]byte{0x03, 0xAA, 0xBB, 0xCC}, signature...)

	packet, err := DecodeKeyServerboundPacket(streams.NewMinecraftStreamFromBuffer(bytes.NewBuffer(body)))
	if err != nil {
		t.Fatalf("decode error = %v", err)
	}

	key, ok := packet.(*KeyServerboundPacket)
	if !ok {
		t.Fatalf("decoded %T, want a key packet", packet)
	}

	if !bytes.Equal(key.PublicKey, []byte{0xAA, 0xBB, 0xCC}) {
		t.Errorf("public key = % x, want aa bb cc", key.PublicKey)
	}

	if !bytes.Equal(key.Signature, signature) {
		t.Errorf("signature = % x, want % x", key.Signature, signature)
	}
}

func TestDecodeKeyServerboundPacketRefusesWhatItCannotHold(t *testing.T) {
	tests := []struct {
		name string
		body []byte
	}{
		// The length arrives from the connection and is what the buffer is
		// allocated from, before a byte of the key has been read.
		{name: "a key longer than any key", body: []byte{0x80, 0x80, 0x80, 0x01}},
		{name: "a signature cut short", body: append([]byte{0x01, 0xAA}, bytes.Repeat([]byte{0x5A}, 31)...)},
		{name: "no signature at all", body: []byte{0x01, 0xAA}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := DecodeKeyServerboundPacket(streams.NewMinecraftStreamFromBuffer(bytes.NewBuffer(test.body))); err == nil {
				t.Error("error = nil, want the body refused")
			}
		})
	}
}

func TestKeyServerboundPacketStringKeepsTheFieldsToItself(t *testing.T) {
	packet := &KeyServerboundPacket{PublicKey: make([]byte, 44), Signature: make([]byte, 32)}

	want := "KeyServerboundPacket{PublicKey:44 bytes Signature:32 bytes}"
	if got := packet.String(); got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
}

func TestDecodeOptionsAppliedServerboundPacket(t *testing.T) {
	packet, err := DecodeOptionsAppliedServerboundPacket(streams.NewMinecraftStreamFromBuffer(new(bytes.Buffer)))
	if err != nil {
		t.Fatalf("decode error = %v", err)
	}

	if _, ok := packet.(*OptionsAppliedServerboundPacket); !ok {
		t.Fatalf("decoded %T, want an options applied packet", packet)
	}

	if got, want := packet.String(), "OptionsAppliedServerboundPacket{}"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
}
