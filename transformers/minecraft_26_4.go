package transformers

import (
	"fmt"
	"github.com/Shonz1/go-void-limbo/streams"
)

// DowngradeLoginSuccessTo26_3 rewrites the login success packet from what 26.4
// sends into what 26.3 reads.
//
// 26.4 appended a byte of options, which says what the connection starts doing
// once the packet is acknowledged. 26.3 has no field for it and nothing it
// could mean there: a 26.3 client started framing for compression when it was
// told the threshold, and the cipher was on before this packet was written.
// The byte comes off, behind a profile that has to be walked since its
// properties are an array of strings.
func DowngradeLoginSuccessTo26_3(in *streams.MinecraftStream, out *streams.MinecraftStream) error {
	// The profile's uuid.
	if err := copyBytes(in, out, uuidSize); err != nil {
		return err
	}

	// The username.
	if err := copyString(in, out); err != nil {
		return err
	}

	if err := copyProfileProperties(in, out); err != nil {
		return err
	}

	// The session id.
	if err := copyBytes(in, out, uuidSize); err != nil {
		return err
	}

	// The options, read so that they are consumed and never written.
	_, err := in.ReadByte()

	return err
}

// DowngradePlayLoginTo26_3 rewrites the play phase login packet from what 26.4
// sends into what 26.3 reads.
//
// 26.4 took two fields out of the spawn info: the hashed seed, a long between
// the dimension's name and the game mode, and the debug flag, a bool between
// the previous game mode and the flat flag. 26.3 reads both, so both go back
// in: the seed as zero, which is what this server sent while it had the field,
// and the flag as false, since a limbo is no debug world.
func DowngradePlayLoginTo26_3(in *streams.MinecraftStream, out *streams.MinecraftStream) error {
	if err := copyPlayLoginHead(in, out); err != nil {
		return err
	}

	// Dimension type id and dimension name.
	if _, err := copyVarInt(in, out); err != nil {
		return err
	}

	if err := copyString(in, out); err != nil {
		return err
	}

	// The hashed seed.
	if err := out.WriteLong(0); err != nil {
		return err
	}

	// The game mode and the previous one, both var ints.
	for range 2 {
		if _, err := copyVarInt(in, out); err != nil {
			return err
		}
	}

	// Is debug.
	if err := out.WriteBoolean(false); err != nil {
		return err
	}

	// Is flat, the death location, the portal cooldown, the sea level and the
	// two flags at the end, none of which moved.
	return copyRest(in, out)
}

// DowngradeAddEntityTo26_3 rewrites the add entity packet from what 26.4 sends
// into what 26.3 reads.
//
// The packet's shape is identical in the two; what moved is the entity type
// registry behind one of its fields, where 26.4's additions renumbered the
// player. The only entity this server ever spawns is a player, so the one id
// is the whole mapping.
func DowngradeAddEntityTo26_3(in *streams.MinecraftStream, out *streams.MinecraftStream) error {
	return downgradeAddEntityType(in, out, playerEntityType26_4, playerEntityType26_3)
}

// DowngradeEntityPositionSyncTo26_3 rewrites the entity position sync packet
// from what 26.4 sends into what 26.3 reads.
//
// 26.4 put the head's yaw between the pitch and the ground flag. 26.3 has no
// field for it and turns a head only by the rotate head packet, which this
// server sends beside a move that turned, so the float comes off and nothing
// is lost with it. The path in front is copied as it is, whichever kind it
// is: its length is what the 26.3 step's own rewrite works out, and what this
// one needs is only the five bytes at the end.
func DowngradeEntityPositionSyncTo26_3(in *streams.MinecraftStream, out *streams.MinecraftStream) error {
	body, err := in.ReadRest()
	if err != nil {
		return err
	}

	// A float and a bool are the least a body can end in.
	const tail = 4 + 1

	if len(body) < tail {
		return fmt.Errorf("entity position sync is %d bytes, too short to end in a head yaw and a ground flag", len(body))
	}

	if err := out.WriteBytes(body[:len(body)-tail]); err != nil {
		return err
	}

	// The ground flag, with the head's yaw in front of it left behind.
	return out.WriteByte(body[len(body)-1])
}
