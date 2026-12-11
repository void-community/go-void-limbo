package transformers

import (
	"bytes"
	"testing"

	"github.com/Shonz1/go-void-limbo/packets/clientbound/login"
	"github.com/Shonz1/go-void-limbo/packets/clientbound/play"
	"github.com/Shonz1/go-void-limbo/types"
)

// A 26.3 login success is the profile and the session id and nothing after
// them, so what comes out is the body less its last byte, whatever the profile
// in front holds.
func TestDowngradeLoginSuccessTo26_3DropsTheOptions(t *testing.T) {
	signature := "signed"

	cases := []struct {
		name       string
		properties []types.ProfileProperty
	}{
		{"no properties", nil},
		{"a signed property, which is what an authenticated login carries", []types.ProfileProperty{
			{Name: "textures", Value: "skin", Signature: &signature},
			{Name: "other", Value: "value"},
		}},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			sent := encodeClientbound(t, &login.LoginSuccessClientboundPacket{
				Profile:   types.GameProfile{Uuid: "01020304-0506-0708-090a-0b0c0d0e0f10", Username: "Steve", Properties: c.properties},
				SessionId: "11121314-1516-1718-191a-1b1c1d1e1f20",
				Options:   login.ConnectionOptionCompression,
			})

			if sent[len(sent)-1] != login.ConnectionOptionCompression {
				t.Fatalf("26.4 ends in %#02x, want the options: the test has the field wrong", sent[len(sent)-1])
			}

			got := runTransformer(t, DowngradeLoginSuccessTo26_3, sent)

			if want := sent[:len(sent)-1]; !bytes.Equal(got, want) {
				t.Errorf("to 26.3 = % x\nwant = % x", got, want)
			}
		})
	}
}

func TestDowngradeLoginSuccessTo26_3RefusesATruncatedBody(t *testing.T) {
	sent := encodeClientbound(t, &login.LoginSuccessClientboundPacket{
		Profile:   types.GameProfile{Uuid: "01020304-0506-0708-090a-0b0c0d0e0f10", Username: "Steve"},
		SessionId: "11121314-1516-1718-191a-1b1c1d1e1f20",
	})

	if err := failingTransformer(t, DowngradeLoginSuccessTo26_3, sent[:len(sent)-1]); err == nil {
		t.Error("error = nil, want a body with no options refused")
	}
}

// The seed goes back in between the dimension's name and the game mode, and
// the debug flag between the previous mode and the flat flag, with everything
// else where it was.
func TestDowngradePlayLoginTo26_3PutsTheSeedAndTheDebugFlagBack(t *testing.T) {
	cases := []struct {
		name          string
		deathLocation *play.GlobalPos
	}{
		{"what a join sends", nil},
		{"with a death location", &play.GlobalPos{Dimension: "minecraft:the_nether", Position: play.BlockPos{X: 1, Y: 2, Z: 3}}},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			packet := &play.LoginClientboundPacket{
				EntityId:           7,
				Dimensions:         []string{"minecraft:overworld", "minecraft:the_nether"},
				MaxPlayers:         20,
				ViewDistance:       10,
				SimulationDistance: 10,
				ShowDeathScreen:    true,
				OnlineMode:         true,
				EnforcesSecureChat: true,
				SpawnInfo: play.SpawnInfo{
					DimensionTypeId:  3,
					Dimension:        "minecraft:overworld",
					GameMode:         types.GameModeCreative,
					PreviousGameMode: types.GameModeAdventure,
					IsFlat:           true,
					DeathLocation:    c.deathLocation,
					PortalCooldown:   400,
					SeaLevel:         63,
				},
			}

			sent := encodeClientbound(t, packet)
			got := runTransformer(t, DowngradePlayLoginTo26_3, sent)

			// Everything up to and including the dimension's name, which is
			// the head, the dimension type id and the string.
			head := len(encodePlayLoginHead(t, packet)) + 1 + 1 + len(packet.SpawnInfo.Dimension)

			want := append([]byte{}, sent[:head]...)
			want = append(want, make([]byte, 8)...)   // the hashed seed, zero
			want = append(want, sent[head:head+2]...) // the two game modes
			want = append(want, 0x00)                 // is debug, false
			want = append(want, sent[head+2:]...)     // is flat and all that follows

			if !bytes.Equal(got, want) {
				t.Errorf("to 26.3 = % x\nwant = % x", got, want)
			}

			if sent[head] != byte(types.GameModeCreative) || sent[head+1] != byte(types.GameModeAdventure)+1 {
				t.Fatalf("26.4 spells the modes as % x at the offset, want creative and adventure: the test has the field wrong", sent[head:head+2])
			}
		})
	}
}

func TestDowngradePlayLoginTo26_3RefusesATruncatedBody(t *testing.T) {
	sent := encodeClientbound(t, &play.LoginClientboundPacket{
		Dimensions: []string{"minecraft:overworld"},
		SpawnInfo:  play.SpawnInfo{Dimension: "minecraft:overworld"},
	})

	// Cut inside the dimension's name, which the step has to walk.
	if err := failingTransformer(t, DowngradePlayLoginTo26_3, sent[:len(sent)-12]); err == nil {
		t.Error("error = nil, want a body that ends early refused")
	}
}

// 161 and 159 are both two byte var ints, so the body keeps its length and
// only the one byte moves.
func TestDowngradeAddEntityTo26_3RenumbersThePlayer(t *testing.T) {
	packet := play.AddEntityClientboundPacket{
		EntityId:     5,
		Uuid:         "01020304-0506-0708-090a-0b0c0d0e0f10",
		EntityTypeId: play.PlayerEntityTypeId,
		X:            1,
		Y:            2,
		Z:            3,
	}

	sent := encodeClientbound(t, &packet)
	got := runTransformer(t, DowngradeAddEntityTo26_3, sent)

	packet.EntityTypeId = playerEntityType26_3
	want := encodeClientbound(t, &packet)

	if !bytes.Equal(got, want) {
		t.Errorf("to 26.3 = % x\nwant = % x", got, want)
	}

	if play.PlayerEntityTypeId != playerEntityType26_4 {
		t.Errorf("the packet numbers the player %d and the step expects %d", play.PlayerEntityTypeId, playerEntityType26_4)
	}
}

func TestDowngradeEntityPositionSyncTo26_3DropsTheHeadYaw(t *testing.T) {
	body := encodeClientbound(t, &play.EntityPositionSyncClientboundPacket{
		EntityId: 2,
		X:        0.5,
		Y:        64,
		Z:        -0.5,
		Yaw:      90,
		Pitch:    -90,
		HeadYaw:  180,
		OnGround: true,
	})

	got := runTransformer(t, DowngradeEntityPositionSyncTo26_3, body)

	want := []byte{
		0x02,
		0x00,                                           // a straight line to the point below
		0x3F, 0xE0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, // x, 0.5
		0x40, 0x50, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, // y, 64
		0xBF, 0xE0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, // z, -0.5
		0x42, 0xB4, 0x00, 0x00, // yaw, 90
		0xC2, 0xB4, 0x00, 0x00, // pitch, -90
		0x01, // on ground, with the head's yaw gone from in front of it
	}

	if !bytes.Equal(got, want) {
		t.Errorf("to 26.3 = % x\nwant = % x", got, want)
	}
}

func TestDowngradeEntityPositionSyncTo26_3RefusesABodyTooShortToHoldAHeadYaw(t *testing.T) {
	if err := failingTransformer(t, DowngradeEntityPositionSyncTo26_3, []byte{0x02, 0x00, 0x01}); err == nil {
		t.Error("error = nil, want a body of three bytes refused")
	}
}
