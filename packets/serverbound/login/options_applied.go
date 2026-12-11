package login

import (
	"github.com/Shonz1/go-void-limbo/streams"
	"github.com/Shonz1/go-void-limbo/types"
)

// OptionsAppliedServerboundPacket confirms a 26.4 client read the apply
// options packet and is about to act on it. It carries no fields, and is the
// last thing the client sends before whatever it was told to apply holds for
// what it sends too.
type OptionsAppliedServerboundPacket struct{}

func (p *OptionsAppliedServerboundPacket) String() string {
	return "OptionsAppliedServerboundPacket{}"
}

func DecodeOptionsAppliedServerboundPacket(_ *streams.MinecraftStream) (types.ServerboundPacket, error) {
	return &OptionsAppliedServerboundPacket{}, nil
}
