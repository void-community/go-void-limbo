package gamedata

// registriesMinecraft26_3 is every registry a 26.3 client is sent, which is all
// 32 of SYNCHRONIZED_REGISTRIES from its own sources for that version. 26.4 has
// the same 32 and two on top: the block sound sets and the dispense
// behaviours.
//
// The two below are a limbo's own decision, as they are for 26.4, and the
// compounds are 26.4's, since the two versions' dimension type and biome
// codecs ask for the same fields. The other thirty come from 26.3's own data
// rather than from 26.4's, because the two versions disagree about the
// contents of entries they both have as well as about which entries exist.
// See data/minecraft_26_3.json.
func registriesMinecraft26_3() ([]Registry, error) {
	registries := []Registry{
		{Name: "minecraft:dimension_type", Entries: []Entry{
			{Name: "minecraft:overworld", Data: overworldDimensionType},
		}},
		{Name: "minecraft:worldgen/biome", Entries: []Entry{
			{Name: "minecraft:plains", Data: plainsBiome},
		}},
	}

	generated, _, err := loadDataFile("minecraft_26_3.json")
	if err != nil {
		return nil, err
	}

	return append(registries, generated...), nil
}

// tagsMinecraft26_3 is every tag a 26.3 client is sent, generated from its own
// jar alongside the registries, for the same reason.
func tagsMinecraft26_3() ([]TagSet, error) {
	_, tags, err := loadDataFile("minecraft_26_3.json")

	return tags, err
}
