package gamedata

import (
	"testing"

	"github.com/Shonz1/go-void-limbo/types"
)

// The ids asserted here are read out of each version's own blocks report, the
// same report the tables are generated from, so what they really check is that
// the compact form reproduces the report it came from.

func TestBlockStatesForEverySupportedVersion(t *testing.T) {
	// How many states each version numbers, from its report. The count pins
	// the table to the version: a table missing a block, or holding another
	// version's, lands somewhere else.
	stateCounts := map[types.ProtocolId]int32{
		types.ProtocolVersions.MINECRAFT_1_16.ID:    17104,
		types.ProtocolVersions.MINECRAFT_1_16_1.ID:  17104,
		types.ProtocolVersions.MINECRAFT_1_7_2.ID:   2816,
		types.ProtocolVersions.MINECRAFT_1_7_6.ID:   2816,
		types.ProtocolVersions.MINECRAFT_1_8.ID:     7770,
		types.ProtocolVersions.MINECRAFT_1_9.ID:     5154,
		types.ProtocolVersions.MINECRAFT_1_9_1.ID:   5154,
		types.ProtocolVersions.MINECRAFT_1_9_2.ID:   5154,
		types.ProtocolVersions.MINECRAFT_1_9_3.ID:   5154,
		types.ProtocolVersions.MINECRAFT_1_10.ID:    5161,
		types.ProtocolVersions.MINECRAFT_1_11.ID:    5269,
		types.ProtocolVersions.MINECRAFT_1_11_1.ID:  5269,
		types.ProtocolVersions.MINECRAFT_1_12.ID:    5365,
		types.ProtocolVersions.MINECRAFT_1_12_1.ID:  5365,
		types.ProtocolVersions.MINECRAFT_1_12_2.ID:  5365,
		types.ProtocolVersions.MINECRAFT_1_13.ID:    8582,
		types.ProtocolVersions.MINECRAFT_1_13_1.ID:  8599,
		types.ProtocolVersions.MINECRAFT_1_13_2.ID:  8599,
		types.ProtocolVersions.MINECRAFT_1_14.ID:    11271,
		types.ProtocolVersions.MINECRAFT_1_14_1.ID:  11271,
		types.ProtocolVersions.MINECRAFT_1_14_2.ID:  11271,
		types.ProtocolVersions.MINECRAFT_1_14_3.ID:  11271,
		types.ProtocolVersions.MINECRAFT_1_14_4.ID:  11271,
		types.ProtocolVersions.MINECRAFT_1_15.ID:    11337,
		types.ProtocolVersions.MINECRAFT_1_15_1.ID:  11337,
		types.ProtocolVersions.MINECRAFT_1_15_2.ID:  11337,
		types.ProtocolVersions.MINECRAFT_1_16_2.ID:  17112,
		types.ProtocolVersions.MINECRAFT_1_16_3.ID:  17112,
		types.ProtocolVersions.MINECRAFT_1_16_4.ID:  17112,
		types.ProtocolVersions.MINECRAFT_1_17.ID:    20342,
		types.ProtocolVersions.MINECRAFT_1_17_1.ID:  20342,
		types.ProtocolVersions.MINECRAFT_1_18.ID:    20342,
		types.ProtocolVersions.MINECRAFT_1_18_2.ID:  20342,
		types.ProtocolVersions.MINECRAFT_1_19.ID:    21448,
		types.ProtocolVersions.MINECRAFT_1_19_1.ID:  21448,
		types.ProtocolVersions.MINECRAFT_1_19_3.ID:  23232,
		types.ProtocolVersions.MINECRAFT_1_19_4.ID:  23725,
		types.ProtocolVersions.MINECRAFT_1_20.ID:    24135,
		types.ProtocolVersions.MINECRAFT_1_20_2.ID:  24276,
		types.ProtocolVersions.MINECRAFT_1_20_3.ID:  26644,
		types.ProtocolVersions.MINECRAFT_1_20_5.ID:  26684,
		types.ProtocolVersions.MINECRAFT_1_21.ID:    26684,
		types.ProtocolVersions.MINECRAFT_1_21_2.ID:  27318,
		types.ProtocolVersions.MINECRAFT_1_21_4.ID:  27866,
		types.ProtocolVersions.MINECRAFT_1_21_5.ID:  27914,
		types.ProtocolVersions.MINECRAFT_1_21_6.ID:  27946,
		types.ProtocolVersions.MINECRAFT_1_21_7.ID:  27946,
		types.ProtocolVersions.MINECRAFT_1_21_9.ID:  29671,
		types.ProtocolVersions.MINECRAFT_1_21_11.ID: 29671,
		types.ProtocolVersions.MINECRAFT_26_1.ID:    29873,
		types.ProtocolVersions.MINECRAFT_26_2.ID:    32366,
		types.ProtocolVersions.MINECRAFT_26_3.ID:    35723,
		types.ProtocolVersions.MINECRAFT_26_4.ID:    37840,
	}

	for _, version := range types.SupportedProtocolVersions {
		states, err := BlockStatesFor(version)
		if err != nil {
			t.Fatalf("BlockStatesFor(%d) error: %v", version.ID, err)
		}

		if got, want := states.StateCount(), stateCounts[version.ID]; got != want {
			t.Errorf("protocol %d: StateCount() = %d, want %d", version.ID, got, want)
		}

		if id, ok := states.Id("minecraft:air", nil); !ok || id != 0 {
			t.Errorf("protocol %d: air = %d, %t, want 0, true", version.ID, id, ok)
		}
	}
}

func TestBlockStatesForUnknownVersion(t *testing.T) {
	if _, err := BlockStatesFor(types.ProtocolVersions.ZERO); err == nil {
		t.Fatal("BlockStatesFor(ZERO) did not report an error")
	}
}

func TestBlockStatesId(t *testing.T) {
	states, err := BlockStatesFor(types.ProtocolVersions.MINECRAFT_26_2)
	if err != nil {
		t.Fatalf("BlockStatesFor() error: %v", err)
	}

	tests := []struct {
		name       string
		block      string
		properties map[string]string
		want       int32
	}{
		{name: "no properties", block: "minecraft:stone", want: 1},
		{name: "one property", block: "minecraft:grass_block", properties: map[string]string{"snowy": "false"}, want: 9},
		{name: "one property other value", block: "minecraft:grass_block", properties: map[string]string{"snowy": "true"}, want: 8},

		// The chest is one of the few blocks whose states do not walk its
		// properties in the order the report lists them, so it is the case
		// that catches a table generated in the wrong order.
		{
			name:       "report order differs from state order",
			block:      "minecraft:chest",
			properties: map[string]string{"type": "single", "facing": "north", "waterlogged": "true"},
			want:       3987,
		},

		{
			name:       "several properties",
			block:      "minecraft:spruce_leaves",
			properties: map[string]string{"distance": "1", "persistent": "true", "waterlogged": "false"},
			want:       281,
		},

		// A property the palette does not mention takes the default state's
		// value: an unmentioned type is single and unmentioned waterlogged is
		// false, which is the chest's default state.
		{name: "missing properties default", block: "minecraft:chest", properties: map[string]string{"facing": "north"}, want: 3988},
		{name: "no properties at all defaults", block: "minecraft:grass_block", want: 9},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := states.Id(tt.block, tt.properties)
			if !ok {
				t.Fatalf("Id(%s, %v) not found", tt.block, tt.properties)
			}

			if got != tt.want {
				t.Errorf("Id(%s, %v) = %d, want %d", tt.block, tt.properties, got, tt.want)
			}
		})
	}
}

func TestBlockStatesIdUnknown(t *testing.T) {
	states, err := BlockStatesFor(types.ProtocolVersions.MINECRAFT_26_2)
	if err != nil {
		t.Fatalf("BlockStatesFor() error: %v", err)
	}

	if _, ok := states.Id("minecraft:no_such_block", nil); ok {
		t.Error("Id() resolved a block that does not exist")
	}

	if _, ok := states.Id("minecraft:grass_block", map[string]string{"snowy": "maybe"}); ok {
		t.Error("Id() resolved a property value that does not exist")
	}
}

// 1.20.3 renamed grass to short grass, so a world saved by a later version
// stores a block every version before it numbers under the older name. The
// table answers to both, with the number the older name has, and only where
// the rename holds: 1.20.3 numbers short grass itself.
func TestBlockStatesIdFollowsARename(t *testing.T) {
	for _, version := range []types.ProtocolVersion{types.ProtocolVersions.MINECRAFT_1_16, types.ProtocolVersions.MINECRAFT_1_16_1, types.ProtocolVersions.MINECRAFT_1_16_2, types.ProtocolVersions.MINECRAFT_1_16_3, types.ProtocolVersions.MINECRAFT_1_16_4, types.ProtocolVersions.MINECRAFT_1_17, types.ProtocolVersions.MINECRAFT_1_17_1, types.ProtocolVersions.MINECRAFT_1_18, types.ProtocolVersions.MINECRAFT_1_18_2, types.ProtocolVersions.MINECRAFT_1_19, types.ProtocolVersions.MINECRAFT_1_19_1, types.ProtocolVersions.MINECRAFT_1_19_3, types.ProtocolVersions.MINECRAFT_1_19_4, types.ProtocolVersions.MINECRAFT_1_20, types.ProtocolVersions.MINECRAFT_1_20_2} {
		states, err := BlockStatesFor(version)
		if err != nil {
			t.Fatalf("BlockStatesFor() error: %v", err)
		}

		older, ok := states.Id("minecraft:grass", nil)
		if !ok {
			t.Fatalf("Id(grass) did not resolve on protocol %d, whose jar names it", version.ID)
		}

		if newer, ok := states.Id("minecraft:short_grass", nil); !ok || newer != older {
			t.Errorf("Id(short_grass) = %d, %t on protocol %d, want grass's %d, true", newer, ok, version.ID, older)
		}
	}

	states, err := BlockStatesFor(types.ProtocolVersions.MINECRAFT_1_20_3)
	if err != nil {
		t.Fatalf("BlockStatesFor() error: %v", err)
	}

	if _, ok := states.Id("minecraft:grass", nil); ok {
		t.Error("Id(grass) resolved on 1.20.3, which is where the block became short grass")
	}

	if _, ok := states.Id("minecraft:short_grass", nil); !ok {
		t.Error("Id(short_grass) did not resolve on 1.20.3, whose jar names it")
	}
}

// 1.17 renamed the grass path and split the cauldron by what it holds, and
// 1.16.4 answers to the newer names with the blocks it has: the path under
// its older name, and the water cauldron as its own cauldron at the same
// level.
func TestBlockStatesIdFollowsThe1_17RenamesOn1_16_4(t *testing.T) {
	states, err := BlockStatesFor(types.ProtocolVersions.MINECRAFT_1_16_4)
	if err != nil {
		t.Fatalf("BlockStatesFor() error: %v", err)
	}

	older, ok := states.Id("minecraft:grass_path", nil)
	if newer, renamed := states.Id("minecraft:dirt_path", nil); !ok || !renamed || newer != older {
		t.Errorf("Id(dirt_path) = %d, %t, want grass_path's %d, %t", newer, renamed, older, ok)
	}

	empty, ok := states.Id("minecraft:cauldron", nil)
	if !ok {
		t.Fatal("Id(cauldron) did not resolve on 1.16.4, whose jar names it")
	}

	for level, name := range []string{"1", "2", "3"} {
		filled, ok := states.Id("minecraft:water_cauldron", map[string]string{"level": name})
		if want := empty + int32(level) + 1; !ok || filled != want {
			t.Errorf("Id(water_cauldron level %s) = %d, %t, want the cauldron at that level, %d", name, filled, ok, want)
		}
	}

	newer, err := BlockStatesFor(types.ProtocolVersions.MINECRAFT_1_17)
	if err != nil {
		t.Fatalf("BlockStatesFor() error: %v", err)
	}

	if _, ok := newer.Id("minecraft:grass_path", nil); ok {
		t.Error("Id(grass_path) resolved on 1.17, which is where the block became the dirt path")
	}
}

func TestBlockStatesDefaultId(t *testing.T) {
	states, err := BlockStatesFor(types.ProtocolVersions.MINECRAFT_26_2)
	if err != nil {
		t.Fatalf("BlockStatesFor() error: %v", err)
	}

	if id, ok := states.DefaultId("minecraft:chest"); !ok || id != 3988 {
		t.Errorf("DefaultId(chest) = %d, %t, want 3988, true", id, ok)
	}

	if _, ok := states.DefaultId("minecraft:no_such_block"); ok {
		t.Error("DefaultId() resolved a block that does not exist")
	}
}

// 1.20.2 gave the heads and skulls a powered property and the barrier a
// waterlogged one, so a world saved by a later version stores properties
// 1.20 has no value for. A property the version's block does not have is
// one it cannot express and is passed over, so the block still resolves to
// the state its other properties name rather than to a hole.
func TestBlockStatesIdPassesOverAPropertyTheVersionLacks(t *testing.T) {
	states, err := BlockStatesFor(types.ProtocolVersions.MINECRAFT_1_20)
	if err != nil {
		t.Fatalf("BlockStatesFor() error: %v", err)
	}

	rotated, ok := states.Id("minecraft:player_head", map[string]string{"rotation": "3"})
	if !ok {
		t.Fatal("Id(player_head rotation=3) did not resolve on 1.20")
	}

	if got, ok := states.Id("minecraft:player_head", map[string]string{"rotation": "3", "powered": "false"}); !ok || got != rotated {
		t.Errorf("Id(player_head rotation=3 powered=false) = %d, %t on 1.20, want %d, true", got, ok, rotated)
	}
}
