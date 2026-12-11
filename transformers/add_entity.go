package transformers

import (
	"fmt"
	"github.com/Shonz1/go-void-limbo/streams"
)

// The id minecraft:player has in each version's entity type registry. The
// registry gains entries almost every version, and the ones that sort before
// the player shift its number, so the add entity packet -- encoded once, with
// the latest id -- has its type field rewritten at every step where the number
// moved. Each id here is read out of that version's own registry report. 26.4
// added two that sort before the player -- the frostbite and the ice ball --
// so 26.3 sits two lower. 26.3
// added three that sort before the player -- the cushion and the poplar boat
// and chest boat -- so 26.2 sits three lower. The
// number is not monotonic: 1.21.2 still had the transient creaking, which
// 1.21.4 retired, so the player sits one higher there than on 1.21.4. And
// 1.21.2 is where the biggest jump is, twenty entries: the boats and chest
// boats became one entity type per wood there, and the creaking arrived. Below
// that the number holds still for one step: 1.21 added no entity type, so
// 1.20.5 numbers the player as 1.21 does and needs no rewrite there. 1.20.5
// itself added four that sort before the player -- the armadillo, the bogged,
// the breeze's wind charge and the ominous item spawner -- so 1.20.3 sits
// four lower. And 1.20.3 added two of its own, the breeze and its wind
// charge, both before the player, so 1.20.2 sits two lower again. 1.20.2
// added no entity type, so 1.20 numbers the player as 1.20.2 does -- though
// it spawns one from a packet of its own, which the 1.20.2 step rewrites the
// add entity packet into.
const (
	playerEntityType26_4    = 161
	playerEntityType26_3    = 159
	playerEntityType26_2    = 156
	playerEntityType26_1    = 155
	playerEntityType1_21_11 = 155
	playerEntityType1_21_9  = 151
	playerEntityType1_21_7  = 149
	playerEntityType1_21_6  = 149
	playerEntityType1_21_5  = 148
	playerEntityType1_21_4  = 147
	playerEntityType1_21_2  = 148
	playerEntityType1_21    = 128
	playerEntityType1_20_5  = 128
	playerEntityType1_20_3  = 124
	playerEntityType1_20_2  = 122
)

// downgradeAddEntityType rewrites the entity type field of an add entity
// packet, the only field of it that registry renumbering moves. The fields in
// front of the type are fixed width, and everything after it is copied
// untouched.
func downgradeAddEntityType(in *streams.MinecraftStream, out *streams.MinecraftStream, from, to int32) error {
	// The entity id.
	if _, err := copyVarInt(in, out); err != nil {
		return err
	}

	// The entity's uuid.
	if err := copyBytes(in, out, uuidSize); err != nil {
		return err
	}

	entityType, err := in.ReadVarInt()
	if err != nil {
		return err
	}

	// The player is the only entity this server spawns, so the one id is the
	// whole mapping, and anything else is a packet this transformer was never
	// taught.
	if entityType != from {
		return fmt.Errorf("add entity carries entity type %d, expected the player's %d", entityType, from)
	}

	if err := out.WriteVarInt(to); err != nil {
		return err
	}

	return copyRest(in, out)
}
