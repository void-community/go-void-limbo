package gamedata

import (
	"github.com/Shonz1/go-void-limbo/nbt"
	"github.com/Shonz1/go-void-limbo/types"
)

// NewDefaultProvider builds the provider for the versions this server speaks.
//
// Adding a version means adding a set here. Start it as a copy of the set below
// and apply the differences: registry content changes unpredictably between
// versions, so a chain of shared bases becomes harder to read than the
// duplication it saves.
//
// Each set is encoded as soon as it is loaded, before the next is read. A
// version's registries parse into a tree several times the size of the bytes
// they encode to, and twenty-two of those held at once until the last is read
// is what this process would peak at for no reason; one at a time, the peak
// is one tree.
func NewDefaultProvider() (*Provider, error) {
	sets := []struct {
		minProtocol types.ProtocolId
		registries  func() ([]Registry, error)
		tags        func() ([]TagSet, error)
	}{
		// 1.12.2 is sent neither registries nor tags, having no packet for
		// either, and 1.7.2, with no more of a packet for them than 1.7.6,
		// 1.8, 1.9, 1.9.1, 1.9.2, 1.9.3, 1.10, 1.11, 1.11.1, 1.12, 1.12.1 and
		// 1.12.2, is what the set starts at.
		{types.ProtocolVersions.MINECRAFT_1_7_2.ID, registriesMinecraft1_12_2, tagsMinecraft1_12_2},
		// 1.13 is sent no registry, and the tags of its own jar, which hold
		// no entity type's and two fewer block tags than 1.13.1's.
		{types.ProtocolVersions.MINECRAFT_1_13.ID, registriesMinecraft1_13_2, tagsMinecraft1_13},
		// 1.13.2 is sent no registry, and the tags of its own jar, which
		// hold no entity type's. 1.13.1 is what the set starts at, its jar's
		// tags being 1.13.2's to the byte.
		{types.ProtocolVersions.MINECRAFT_1_13_1.ID, registriesMinecraft1_13_2, tagsMinecraft1_13_2},
		// 1.14.4 is sent no registry either, and the tags of its own jar.
		// 1.14.3 and 1.14.2 are sent the same set, the three jars' tags being
		// the same files with the same contents, and 1.14.1 as well: its jar's
		// tags are the same files by name, and 1.14.2 changed the contents of
		// the slabs alone, and contents are not sent. 1.14 is what the set
		// starts at, its jar's tags being 1.14.1's to the byte.
		{types.ProtocolVersions.MINECRAFT_1_14.ID, registriesMinecraft1_14_4, tagsMinecraft1_14_4},
		// 1.15.2 is sent no registry, and the tags of its own jar. 1.15.1 and
		// 1.15 are sent the same set, which starts at 1.15: the three jars'
		// tags are the same files with the same contents.
		{types.ProtocolVersions.MINECRAFT_1_15.ID, registriesMinecraft1_15_2, tagsMinecraft1_15_2},
		// 1.16 is sent 1.16.1's set, which starts at it: the two jars' tags
		// are the same files with the same contents, and their codecs and
		// their data generators' reports are the same as well.
		{types.ProtocolVersions.MINECRAFT_1_16.ID, registriesMinecraft1_16_1, tagsMinecraft1_16_1},
		// 1.16.2 and 1.16.3 are sent 1.16.4's set, which starts at the older
		// of them: the three jars' tags are the same files with the same
		// contents, and their codecs and their data generators' reports are
		// the same as well.
		{types.ProtocolVersions.MINECRAFT_1_16_2.ID, registriesMinecraft1_16_4, tagsMinecraft1_16_4},
		// 1.17 shares 1.17.1's set: the codecs and the tags' names are the same.
		{types.ProtocolVersions.MINECRAFT_1_17.ID, registriesMinecraft1_17_1, tagsMinecraft1_17_1},
		{types.ProtocolVersions.MINECRAFT_1_18.ID, registriesMinecraft1_18, tagsMinecraft1_18},
		{types.ProtocolVersions.MINECRAFT_1_18_2.ID, registriesMinecraft1_18_2, tagsMinecraft1_18_2},
		{types.ProtocolVersions.MINECRAFT_1_19.ID, registriesMinecraft1_19, tagsMinecraft1_19},
		{types.ProtocolVersions.MINECRAFT_1_19_1.ID, registriesMinecraft1_19_1, tagsMinecraft1_19_1},
		{types.ProtocolVersions.MINECRAFT_1_19_3.ID, registriesMinecraft1_19_3, tagsMinecraft1_19_3},
		{types.ProtocolVersions.MINECRAFT_1_19_4.ID, registriesMinecraft1_19_4, tagsMinecraft1_19_4},
		{types.ProtocolVersions.MINECRAFT_1_20.ID, registriesMinecraft1_20, tagsMinecraft1_20},
		{types.ProtocolVersions.MINECRAFT_1_20_2.ID, registriesMinecraft1_20_2, tagsMinecraft1_20_2},
		{types.ProtocolVersions.MINECRAFT_1_20_3.ID, registriesMinecraft1_20_3, tagsMinecraft1_20_3},
		{types.ProtocolVersions.MINECRAFT_1_20_5.ID, registriesMinecraft1_20_5, tagsMinecraft1_20_5},
		{types.ProtocolVersions.MINECRAFT_1_21.ID, registriesMinecraft1_21, tagsMinecraft1_21},
		{types.ProtocolVersions.MINECRAFT_1_21_2.ID, registriesMinecraft1_21_2, tagsMinecraft1_21_2},
		{types.ProtocolVersions.MINECRAFT_1_21_4.ID, registriesMinecraft1_21_4, tagsMinecraft1_21_4},
		{types.ProtocolVersions.MINECRAFT_1_21_5.ID, registriesMinecraft1_21_5, tagsMinecraft1_21_5},
		{types.ProtocolVersions.MINECRAFT_1_21_6.ID, registriesMinecraft1_21_6, tagsMinecraft1_21_6},
		{types.ProtocolVersions.MINECRAFT_1_21_7.ID, registriesMinecraft1_21_7, tagsMinecraft1_21_7},
		{types.ProtocolVersions.MINECRAFT_1_21_9.ID, registriesMinecraft1_21_9, tagsMinecraft1_21_9},
		{types.ProtocolVersions.MINECRAFT_1_21_11.ID, registriesMinecraft1_21_11, tagsMinecraft1_21_11},
		{types.ProtocolVersions.MINECRAFT_26_1.ID, registriesMinecraft26_1, tagsMinecraft26_1},
		{types.ProtocolVersions.MINECRAFT_26_2.ID, registriesMinecraft26_2, tagsMinecraft26_2},
		{types.ProtocolVersions.MINECRAFT_26_3.ID, registriesMinecraft26_3, tagsMinecraft26_3},
		{types.ProtocolVersions.MINECRAFT_26_4.ID, registriesMinecraft26_4, tagsMinecraft26_4},
	}

	buckets := make([]bucket, 0, len(sets))

	for _, set := range sets {
		registries, err := set.registries()
		if err != nil {
			return nil, err
		}

		tags, err := set.tags()
		if err != nil {
			return nil, err
		}

		encoded, err := encodeSet(Set{MinProtocol: set.minProtocol, Registries: registries, Tags: tags})
		if err != nil {
			return nil, err
		}

		buckets = append(buckets, encoded)
	}

	return newProvider(buckets)
}

// registriesMinecraft26_4 is every registry the client is sent, which is all 34
// of SYNCHRONIZED_REGISTRIES from its own sources for this version. That list is
// not one to guess at: a registry the client expects and never receives
// disconnects it. Recheck it against the jar whenever a version is added.
//
// Only the two below are a limbo's own decision. The client builds a registry
// from exactly what arrives, so these are not a subset it fills in afterwards --
// one entry means a registry of one, and everything later refers to it by id 0.
//
// The other thirty-two are generated from the client's own data, because it
// will not have them any other way: 26.3's thirty, and the two 26.4 began to
// synchronize -- the block sound sets and the dispense behaviours, whose
// entries are lists as the block transformers' are. See
// data/minecraft_26_4.json.
func registriesMinecraft26_4() ([]Registry, error) {
	registries := []Registry{
		{Name: "minecraft:dimension_type", Entries: []Entry{
			{Name: "minecraft:overworld", Data: overworldDimensionType},
		}},
		{Name: "minecraft:worldgen/biome", Entries: []Entry{
			{Name: "minecraft:plains", Data: plainsBiome},
		}},
	}

	generated, _, err := loadDataFile("minecraft_26_4.json")
	if err != nil {
		return nil, err
	}

	return append(registries, generated...), nil
}

// tagsMinecraft26_4 is every tag the 26.4 client's jar declares, all of them
// empty. The client resolves tags it needs while building item components at
// the end of the configuration phase, and a tag it asks for that was never
// declared throws rather than defaulting to empty, so declaring all of them is
// what makes that lookup total. 26.4 has a sixteenth set to declare, the
// block sound sets' own, since that registry is one it now receives.
func tagsMinecraft26_4() ([]TagSet, error) {
	_, tags, err := loadDataFile("minecraft_26_4.json")

	return tags, err
}

// overworldDimensionType is the dimension the play login packet points at, as
// 26.4, 26.3 and 26.2 read it: the three versions' codecs ask for the same
// fields.
//
// These are exactly the fields DimensionType's codec requires, and nothing else.
// Reading them off the codec beats copying the client's own overworld, which
// carries six optional fields on top: has_fixed_time, skybox, cardinal_light,
// attributes, timelines and default_clock. Each is a value a limbo does not need
// and can only get wrong, and two of them reach into registries that would then
// have to be synced as well, so all six are left to their defaults.
//
// The schema moved a long way from 1.21. The booleans that described how a
// dimension behaves (natural, ultrawarm, piglin_safe, has_raids, bed_works,
// respawn_anchor_works) and the effects identifier are gone; what survives of
// the monster settings is inlined here rather than nested.
//
// The vertical bounds decide where the client accepts chunks and draws the void
// fog, so they have to agree with whatever the play phase sends. The codec
// checks them: height at least 16 and a multiple of 16, min_y a multiple of 16,
// and logical_height no higher than height.
var overworldDimensionType = nbt.Compound{
	"ambient_light":          nbt.Float(0),
	"coordinate_scale":       nbt.Double(1),
	"has_ceiling":            nbt.Byte(0),
	"has_ender_dragon_fight": nbt.Byte(0),
	"has_skylight":           nbt.Byte(1),
	"height":                 nbt.Int(384),
	// The set of blocks that burn forever, empty because nothing here burns.
	//
	// This is a set of blocks, where 1.21 had the name of a block tag. A set
	// still reads the "#minecraft:infiniburn_overworld" the client's own
	// overworld uses, but only as one of two accepted forms, and that form
	// needs the tag bound by an Update Tags packet a limbo does not send. The
	// other form is a plain list of blocks, which when empty resolves without
	// consulting the block registry at all.
	"infiniburn":                      nbt.List{},
	"logical_height":                  nbt.Int(384),
	"min_y":                           nbt.Int(-64),
	"monster_spawn_block_light_limit": nbt.Int(0),
	// An int provider. This is the shape the client's own overworld uses, and
	// nothing here spawns monsters anyway.
	"monster_spawn_light_level": nbt.Compound{
		"type":          nbt.String("minecraft:uniform"),
		"min_inclusive": nbt.Int(0),
		"max_inclusive": nbt.Int(7),
	},
}

// plainsBiome is what every chunk a limbo sends is made of. The colours are the
// only part a player can see, since nothing here generates terrain or weather.
//
// The generation fields the client ships with (features, carvers, spawners) are
// absent because the client is not sent them: biomes cross the wire through a
// reduced codec carrying only what rendering needs. That codec is the same in
// every version from 1.21.11 on, so the one compound serves them all.
var plainsBiome = nbt.Compound{
	"has_precipitation": nbt.Byte(0),
	"temperature":       nbt.Float(0.8),
	"downfall":          nbt.Float(0.4),
	"effects": nbt.Compound{
		"water_color": nbt.String("#3f76e4"),
	},
	"attributes": nbt.Compound{
		"minecraft:visual/sky_color": nbt.String("#78a7ff"),
	},
}
