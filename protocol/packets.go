package protocol

import (
	"github.com/Shonz1/go-void-limbo/handlers"
	clientboundCommon "github.com/Shonz1/go-void-limbo/packets/clientbound/common"
	clientboundConfiguration "github.com/Shonz1/go-void-limbo/packets/clientbound/configuration"
	clientboundLogin "github.com/Shonz1/go-void-limbo/packets/clientbound/login"
	clientboundPlay "github.com/Shonz1/go-void-limbo/packets/clientbound/play"
	clientboundStatus "github.com/Shonz1/go-void-limbo/packets/clientbound/status"
	serverboundCommon "github.com/Shonz1/go-void-limbo/packets/serverbound/common"
	"github.com/Shonz1/go-void-limbo/packets/serverbound/configuration"
	"github.com/Shonz1/go-void-limbo/packets/serverbound/handshake"
	"github.com/Shonz1/go-void-limbo/packets/serverbound/login"
	serverboundPlay "github.com/Shonz1/go-void-limbo/packets/serverbound/play"
	"github.com/Shonz1/go-void-limbo/packets/serverbound/status"
	"github.com/Shonz1/go-void-limbo/transformers"
	"github.com/Shonz1/go-void-limbo/types"
	"reflect"
)

// The versions the tables below give ids for. A packet is spoken by a version
// when the version appears in that packet's ids, and by no version that does
// not.
var (
	// protocolZero is the version a connection speaks before its handshake
	// says otherwise, which only the handshake itself is read at.
	protocolZero = types.ProtocolVersions.ZERO.ID

	protocol1_7_2   = types.ProtocolVersions.MINECRAFT_1_7_2.ID
	protocol1_7_6   = types.ProtocolVersions.MINECRAFT_1_7_6.ID
	protocol1_8     = types.ProtocolVersions.MINECRAFT_1_8.ID
	protocol1_9     = types.ProtocolVersions.MINECRAFT_1_9.ID
	protocol1_9_1   = types.ProtocolVersions.MINECRAFT_1_9_1.ID
	protocol1_9_2   = types.ProtocolVersions.MINECRAFT_1_9_2.ID
	protocol1_9_3   = types.ProtocolVersions.MINECRAFT_1_9_3.ID
	protocol1_10    = types.ProtocolVersions.MINECRAFT_1_10.ID
	protocol1_11    = types.ProtocolVersions.MINECRAFT_1_11.ID
	protocol1_11_1  = types.ProtocolVersions.MINECRAFT_1_11_1.ID
	protocol1_12    = types.ProtocolVersions.MINECRAFT_1_12.ID
	protocol1_12_1  = types.ProtocolVersions.MINECRAFT_1_12_1.ID
	protocol1_12_2  = types.ProtocolVersions.MINECRAFT_1_12_2.ID
	protocol1_13    = types.ProtocolVersions.MINECRAFT_1_13.ID
	protocol1_13_1  = types.ProtocolVersions.MINECRAFT_1_13_1.ID
	protocol1_13_2  = types.ProtocolVersions.MINECRAFT_1_13_2.ID
	protocol1_14    = types.ProtocolVersions.MINECRAFT_1_14.ID
	protocol1_14_1  = types.ProtocolVersions.MINECRAFT_1_14_1.ID
	protocol1_14_2  = types.ProtocolVersions.MINECRAFT_1_14_2.ID
	protocol1_14_3  = types.ProtocolVersions.MINECRAFT_1_14_3.ID
	protocol1_14_4  = types.ProtocolVersions.MINECRAFT_1_14_4.ID
	protocol1_15    = types.ProtocolVersions.MINECRAFT_1_15.ID
	protocol1_15_1  = types.ProtocolVersions.MINECRAFT_1_15_1.ID
	protocol1_15_2  = types.ProtocolVersions.MINECRAFT_1_15_2.ID
	protocol1_16    = types.ProtocolVersions.MINECRAFT_1_16.ID
	protocol1_16_1  = types.ProtocolVersions.MINECRAFT_1_16_1.ID
	protocol1_16_2  = types.ProtocolVersions.MINECRAFT_1_16_2.ID
	protocol1_16_3  = types.ProtocolVersions.MINECRAFT_1_16_3.ID
	protocol1_16_4  = types.ProtocolVersions.MINECRAFT_1_16_4.ID
	protocol1_17    = types.ProtocolVersions.MINECRAFT_1_17.ID
	protocol1_17_1  = types.ProtocolVersions.MINECRAFT_1_17_1.ID
	protocol1_18    = types.ProtocolVersions.MINECRAFT_1_18.ID
	protocol1_18_2  = types.ProtocolVersions.MINECRAFT_1_18_2.ID
	protocol1_19    = types.ProtocolVersions.MINECRAFT_1_19.ID
	protocol1_19_1  = types.ProtocolVersions.MINECRAFT_1_19_1.ID
	protocol1_19_3  = types.ProtocolVersions.MINECRAFT_1_19_3.ID
	protocol1_19_4  = types.ProtocolVersions.MINECRAFT_1_19_4.ID
	protocol1_20    = types.ProtocolVersions.MINECRAFT_1_20.ID
	protocol1_20_2  = types.ProtocolVersions.MINECRAFT_1_20_2.ID
	protocol1_20_3  = types.ProtocolVersions.MINECRAFT_1_20_3.ID
	protocol1_20_5  = types.ProtocolVersions.MINECRAFT_1_20_5.ID
	protocol1_21    = types.ProtocolVersions.MINECRAFT_1_21.ID
	protocol1_21_2  = types.ProtocolVersions.MINECRAFT_1_21_2.ID
	protocol1_21_4  = types.ProtocolVersions.MINECRAFT_1_21_4.ID
	protocol1_21_5  = types.ProtocolVersions.MINECRAFT_1_21_5.ID
	protocol1_21_6  = types.ProtocolVersions.MINECRAFT_1_21_6.ID
	protocol1_21_7  = types.ProtocolVersions.MINECRAFT_1_21_7.ID
	protocol1_21_9  = types.ProtocolVersions.MINECRAFT_1_21_9.ID
	protocol1_21_11 = types.ProtocolVersions.MINECRAFT_1_21_11.ID
	protocol26_1    = types.ProtocolVersions.MINECRAFT_26_1.ID
	protocol26_2    = types.ProtocolVersions.MINECRAFT_26_2.ID
	protocol26_3    = types.ProtocolVersions.MINECRAFT_26_3.ID
	protocol26_4    = types.ProtocolVersions.MINECRAFT_26_4.ID
)

// packetIds is the id a packet has in each version that carries it.
type packetIds = map[types.ProtocolId]types.PacketId

// serverboundPacket is one packet the server reads, with the id every version
// gives it.
//
// The decoder and the handler belong to the latest version, because that is the
// only version anything is implemented at. What an older client sends is
// carried up to it by the transformers first, so a version that changed a
// packet's shape needs a transformer registered for it and a version that only
// renumbered the packet needs nothing beyond its id here.
type serverboundPacket struct {
	phase   types.Phase
	packet  reflect.Type
	decoder PacketDecoder

	// handler is nil for the packets a limbo has nothing to do about. They are
	// registered all the same: a packet with no decoder is one the read loop can
	// only report as an unknown id, and a joined client sends some of these
	// every tick.
	handler types.PacketHandler

	ids packetIds
}

// clientboundPacket is one packet the server writes, with the id every version
// gives it. How it is encoded lives with the packet itself, at the latest
// version, and the transformers carry what that produces back down.
type clientboundPacket struct {
	phase  types.Phase
	packet reflect.Type
	ids    packetIds
}

// serverboundPackets is every packet the server reads.
//
// 26.4 numbers every packet it reads as 26.3 does, in every phase. What it
// changed is the login: the encryption response at 0x01 is gone, and in its
// place under the same id is the client's half of a key exchange, with the
// options applied packet new at 0x05 -- two packets of their own below, each
// with 26.4's id and no other, beside an encryption response that has every
// id but 26.4's. 26.3 numbers every packet it reads as 26.2 does but one: 26.3 retired the
// swing, which sat at 0x3F, for the punch at 0x2E, and the punch is what the
// swing's row below names for 26.3 -- the one packet in these tables that
// goes by another name on the latest version, and the 26.2 step rewrites
// the swing into it. 26.1 and 26.2 number all of these the same, and the 1.21.x versions from
// 1.21.6 on -- which number every one of these identically to each other --
// differ from them only in the play phase, where the packets 26.1 added (the
// attack, game rule and spectate packets among others) shifted the ids of
// everything registered after them. 1.21.5 sits one lower again through most
// of that phase: 1.21.6 is where the change game mode packet landed, at 0x04,
// and every play packet this server reads but the teleport acknowledgement
// is registered after it. 1.21.4 numbers all but one of these as 1.21.5
// does: 1.21.5 inserted the set test block packet at 0x39, and of the
// packets this server reads only the swing is registered after it. 1.21.2
// sits one lower than 1.21.4 from 0x23 on: 1.21.4 split the pick item packet
// at 0x22 in two, and the player input and the swing are registered after
// it. 1.21.2 has no player loaded packet at all -- 1.21.4 is where it
// appeared -- and 1.21 has no client tick end either, which 1.21.2 added at
// 0x0B and shifted everything after it by: the two absences in these tables
// that mean what they say. Every other play packet 1.21 reads sits two lower
// than on 1.21.2, but the teleport acknowledgement at 0x00, since 1.21.2
// also added the bundle item selected packet at 0x02. Outside the play phase
// 1.21 numbers everything as 1.21.2 does. 1.20.5 numbers everything as 1.21
// does, in every phase: 1.21 added no serverbound packet at all, which the
// two jars' protocol registrations agree on. 1.20.3 sits three lower than
// 1.20.5 through the play phase from the keep alive on, and one lower in the
// configuration phase from the finish acknowledgement on: 1.20.5 added the
// cookie response to both, and two more play packets in front of the keep
// alive. The login and status phases are numbered alike. 1.20.2 sits one
// lower than 1.20.3 through the play phase from the keep alive on: 1.20.3
// added the container slot state change at 0x0F, for the crafter, in front
// of everything this server reads but the teleport acknowledgement. Every
// other phase is numbered alike. 1.20 sits two lower than 1.20.2 through the
// play phase from the keep alive on: 1.20.2 added the chunk batch received
// and the configuration acknowledgement in front of it. 1.20 has no
// configuration phase at all, and so no login acknowledgement and no packet
// of that phase: the three absences in these tables that mean what they say
// at the bottom of the chain, alongside the two at the top. 1.19.4 is
// numbered as 1.20 is in every phase, with the same three absences: 1.20
// added no packet and retired none, in either direction. 1.19.3 sits one
// lower than 1.19.4 through the play phase from the keep alive to the player
// input, with the same three absences: 1.19.4 moved the chat session update
// from the end of the phase to 0x06, in front of everything this server
// reads but the teleport acknowledgement, and the swing sits behind where it
// came from, so it is numbered alike. The login and status phases are
// numbered alike. 1.19.1 sits one higher than 1.19.3 through the play phase
// from the keep alive to the player input, with the same three absences:
// 1.19.3 retired the chat preview at 0x06, which sat in front of everything
// this server reads but the teleport acknowledgement, and put the chat
// session update at the end of the phase in its place, behind the swing, so
// the swing is numbered alike. The login and status phases are numbered
// alike. 1.19 sits one lower than 1.19.1 through the play phase from the
// keep alive to the swing, with the same three absences: 1.19.1 added the
// chat acknowledgement at 0x03, in front of everything this server reads
// but the teleport acknowledgement. The login and status phases are
// numbered alike. 1.18.2 sits two lower than 1.19 through the play phase
// from the keep alive to the swing, with the same three absences: 1.19
// added the chat command at 0x03 and the chat preview at 0x05, in front of
// everything this server reads but the teleport acknowledgement. The login
// and status phases are numbered alike. 1.18 numbers every phase as 1.18.2
// does: 1.18.2 added no packet and retired none, in either direction, which
// the two jars' protocol registrations agree on. 1.17.1 numbers everything
// it reads as 1.18 does, 1.18 having added no serverbound packet, and 1.17
// as 1.17.1 does, in both directions. 1.16.4 sits one higher than 1.17
// through the play phase from the keep alive to the player input, with the
// same three absences: it still has the container acknowledgement at 0x07,
// in front of everything this server reads but the teleport
// acknowledgement, which 1.17 retired for the pong at 0x1D, behind the
// player input and in front of the swing, so the swing is numbered alike.
// The login and status phases are numbered alike. 1.16.3 numbers every
// phase as 1.16.4 does, in both directions, and 1.16.2 as 1.16.3 does: the
// three jars register the same packets in the same order. 1.16.1 numbers
// every packet this server reads as they do but the swing, one lower at
// 0x2B: 1.16.2 split the recipe book update at 0x1E in two, and of the
// packets this server reads only the swing is registered after it. 1.16
// numbers every phase as 1.16.1 does, the two jars' connection protocol
// being one class byte for byte. 1.15.2 sits one lower from the keep alive
// on: it has no jigsaw generate, which 1.16 put at 0x0F. 1.15.1 numbers
// every phase as 1.15.2 does, its connection protocol registering the same
// packets in the same order, and 1.15 as 1.15.1 does, the two jars'
// connection protocol being one class byte for byte. 1.14.4 numbers every
// phase as 1.15 does: 1.15 added no serverbound packet and retired none.
// 1.14.3 numbers every phase as 1.14.4 does, its connection protocol
// registering the same serverbound packets in the same order, and 1.14.2
// as 1.14.3 does, for the same reason, and 1.14.1 as 1.14.2 does, the two
// jars' connection protocol being one class byte for byte, and 1.14 as
// 1.14.1 does, its connection protocol registering the same packets in the
// same order. 1.13.2 numbers the play phase its own way: 1.14 put the set
// difficulty at 0x02, in front of everything this server reads but the
// teleport acknowledgement, so the keep alive sits one lower; moved the
// status-only move from in front of the other three moves to behind them,
// and put the lock difficulty where it was, so 1.13.2 reads that move at
// 0x0F, the other three one lower, and the player command and the player
// input behind them two lower; and added one more packet in front of the
// swing, which sits three lower. The handshake, status and login phases are
// numbered alike. 1.13.1 numbers every phase as 1.13.2 does, and 1.13 as
// 1.13.1 does: the three register the same packets in the same order.
// 1.12.2 numbers the play phase its own way below them: 1.13 added the block
// and entity tag queries and the book edit in front of the keep alive, which
// sits three lower, as do the four moves behind it; the pick item in front of
// the player command, which sits four lower, as does the player input; and
// the item naming, the trade selection, the beacon, the two command block
// updates and the structure block in front of the swing, which sits ten
// lower. 1.12.2 has no login plugin response -- 1.13 is where the login
// plugin messages appeared -- the one absence in these tables at the very
// bottom of the chain; the status and the rest of the login phase are
// numbered alike. 1.12.1 numbers every phase as 1.12.2 does: the two
// register the same packets in the same order. 1.12 numbers the play phase
// one more way at the very bottom: 1.12.1 took out the prepare crafting
// grid, which 1.12 registers second, so the keep alive and the four moves
// sit one higher on 1.12, and added the craft recipe request in front of the
// player command, which closes the gap again: the player command, the
// player input and the swing sit where 1.12.1 has them. The handshake, the
// status and the login phases are numbered alike. 1.11.1 numbers the play
// phase one more way below that: 1.12 added the prepare crafting grid
// second, so the keep alive sits one lower on 1.11.1; put the base of the
// player moves -- the one with the flags alone -- in front of its three
// moves, where 1.11.1 registers it behind them, so the three moves sit two
// lower and the base two higher; and added the crafting book data in front of the
// player command and the advancement tab in front of the swing, so the
// player command and the player input sit one lower and the swing three.
// The handshake, the status and the login phases are numbered alike. 1.11
// numbers every phase as 1.11.1 does: the two register the same packets in
// the same order, and 1.10 numbers every phase as 1.11 does, the same way,
// and 1.9.3 every phase as 1.10 does. 1.9.2 numbers every phase as 1.9.3
// does but for the clientbound play ids from 0x47 up, which sit one higher
// for the update sign 1.9.3 dropped from 0x46: the teleport is 0x4A. 1.9.1
// numbers every phase as 1.9.2 does, the same way, and 1.9 every phase as
// 1.9.1 does. 1.8 numbers the play phase its own way at the very bottom,
// read off its jar's registrations: 1.9 registered the whole phase afresh
// in both directions, so the keep alive sits at 0x00, the move with the
// flags alone at 0x03 and the three moves behind it with the position and
// rotation last, the swing at 0x0A, and the player command and the player
// input at 0x0B and 0x0C. 1.8 has no teleport acknowledgement -- 1.9 is
// where the teleport took on its id -- the one absence in these tables at
// the very bottom of the chain; the handshake, the status and the login
// phases are numbered alike. 1.7.6 numbers every phase as 1.8 does, under
// every id this server speaks but one: the set compression, which 1.8 added
// to the login phase and 1.7.6 has no id for, so a 1.7.6 connection is never
// told a threshold and never compressed.
// The ids are written out per version anyway
// rather than shared, because a table that says what each version does is
// one where the version that differs shows up as a different number rather
// than as an absence.
var serverboundPackets = []serverboundPacket{
	{
		phase:   types.PhaseHandshake,
		packet:  reflect.TypeOf(handshake.HandshakeServerboundPacket{}),
		decoder: handshake.DecodeHandshakeServerboundPacket,
		handler: handlers.HandleHandshakeServerboundPacket,
		// The handshake is what says which version the client speaks, so it is
		// read before there is a version to read it at.
		ids: packetIds{protocolZero: 0x00},
	},

	// The status phase is answered on every version, including the ones this
	// server cannot be joined on. A client whose protocol is not one of the two
	// below is a client whose handshake left the connection on protocol zero, and
	// it is asking precisely so that its own server list can say the versions do
	// not match. Refusing to answer would leave it with nothing to say that of.
	{
		phase:   types.PhaseStatus,
		packet:  reflect.TypeOf(status.StatusRequestServerboundPacket{}),
		decoder: status.DecodeStatusRequestServerboundPacket,
		handler: handlers.HandleStatusRequestServerboundPacket,
		ids:     packetIds{protocolZero: 0x00, protocol1_7_2: 0x00, protocol1_7_6: 0x00, protocol1_8: 0x00, protocol1_9: 0x00, protocol1_9_1: 0x00, protocol1_9_2: 0x00, protocol1_9_3: 0x00, protocol1_10: 0x00, protocol1_11: 0x00, protocol1_11_1: 0x00, protocol1_12: 0x00, protocol1_12_1: 0x00, protocol1_12_2: 0x00, protocol1_13: 0x00, protocol1_13_1: 0x00, protocol1_13_2: 0x00, protocol1_14: 0x00, protocol1_14_1: 0x00, protocol1_14_2: 0x00, protocol1_14_3: 0x00, protocol1_14_4: 0x00, protocol1_15: 0x00, protocol1_15_1: 0x00, protocol1_15_2: 0x00, protocol1_16: 0x00, protocol1_16_1: 0x00, protocol1_16_2: 0x00, protocol1_16_3: 0x00, protocol1_16_4: 0x00, protocol1_17: 0x00, protocol1_17_1: 0x00, protocol1_18: 0x00, protocol1_18_2: 0x00, protocol1_19: 0x00, protocol1_19_1: 0x00, protocol1_19_3: 0x00, protocol1_19_4: 0x00, protocol1_20: 0x00, protocol1_20_2: 0x00, protocol1_20_3: 0x00, protocol1_20_5: 0x00, protocol1_21: 0x00, protocol1_21_2: 0x00, protocol1_21_4: 0x00, protocol1_21_5: 0x00, protocol1_21_6: 0x00, protocol1_21_7: 0x00, protocol1_21_9: 0x00, protocol1_21_11: 0x00, protocol26_1: 0x00, protocol26_2: 0x00, protocol26_3: 0x00, protocol26_4: 0x00},
	},
	{
		phase:   types.PhaseStatus,
		packet:  reflect.TypeOf(status.PingRequestServerboundPacket{}),
		decoder: status.DecodePingRequestServerboundPacket,
		handler: handlers.HandlePingRequestServerboundPacket,
		ids:     packetIds{protocolZero: 0x01, protocol1_7_2: 0x01, protocol1_7_6: 0x01, protocol1_8: 0x01, protocol1_9: 0x01, protocol1_9_1: 0x01, protocol1_9_2: 0x01, protocol1_9_3: 0x01, protocol1_10: 0x01, protocol1_11: 0x01, protocol1_11_1: 0x01, protocol1_12: 0x01, protocol1_12_1: 0x01, protocol1_12_2: 0x01, protocol1_13: 0x01, protocol1_13_1: 0x01, protocol1_13_2: 0x01, protocol1_14: 0x01, protocol1_14_1: 0x01, protocol1_14_2: 0x01, protocol1_14_3: 0x01, protocol1_14_4: 0x01, protocol1_15: 0x01, protocol1_15_1: 0x01, protocol1_15_2: 0x01, protocol1_16: 0x01, protocol1_16_1: 0x01, protocol1_16_2: 0x01, protocol1_16_3: 0x01, protocol1_16_4: 0x01, protocol1_17: 0x01, protocol1_17_1: 0x01, protocol1_18: 0x01, protocol1_18_2: 0x01, protocol1_19: 0x01, protocol1_19_1: 0x01, protocol1_19_3: 0x01, protocol1_19_4: 0x01, protocol1_20: 0x01, protocol1_20_2: 0x01, protocol1_20_3: 0x01, protocol1_20_5: 0x01, protocol1_21: 0x01, protocol1_21_2: 0x01, protocol1_21_4: 0x01, protocol1_21_5: 0x01, protocol1_21_6: 0x01, protocol1_21_7: 0x01, protocol1_21_9: 0x01, protocol1_21_11: 0x01, protocol26_1: 0x01, protocol26_2: 0x01, protocol26_3: 0x01, protocol26_4: 0x01},
	},

	{
		phase:   types.PhaseLogin,
		packet:  reflect.TypeOf(login.LoginStartServerboundPacket{}),
		decoder: login.DecodeLoginStartServerboundPacket,
		handler: handlers.HandleLoginStartServerboundPacket,
		ids:     packetIds{protocol1_7_2: 0x00, protocol1_7_6: 0x00, protocol1_8: 0x00, protocol1_9: 0x00, protocol1_9_1: 0x00, protocol1_9_2: 0x00, protocol1_9_3: 0x00, protocol1_10: 0x00, protocol1_11: 0x00, protocol1_11_1: 0x00, protocol1_12: 0x00, protocol1_12_1: 0x00, protocol1_12_2: 0x00, protocol1_13: 0x00, protocol1_13_1: 0x00, protocol1_13_2: 0x00, protocol1_14: 0x00, protocol1_14_1: 0x00, protocol1_14_2: 0x00, protocol1_14_3: 0x00, protocol1_14_4: 0x00, protocol1_15: 0x00, protocol1_15_1: 0x00, protocol1_15_2: 0x00, protocol1_16: 0x00, protocol1_16_1: 0x00, protocol1_16_2: 0x00, protocol1_16_3: 0x00, protocol1_16_4: 0x00, protocol1_17: 0x00, protocol1_17_1: 0x00, protocol1_18: 0x00, protocol1_18_2: 0x00, protocol1_19: 0x00, protocol1_19_1: 0x00, protocol1_19_3: 0x00, protocol1_19_4: 0x00, protocol1_20: 0x00, protocol1_20_2: 0x00, protocol1_20_3: 0x00, protocol1_20_5: 0x00, protocol1_21: 0x00, protocol1_21_2: 0x00, protocol1_21_4: 0x00, protocol1_21_5: 0x00, protocol1_21_6: 0x00, protocol1_21_7: 0x00, protocol1_21_9: 0x00, protocol1_21_11: 0x00, protocol26_1: 0x00, protocol26_2: 0x00, protocol26_3: 0x00, protocol26_4: 0x00},
	},
	{
		phase:   types.PhaseLogin,
		packet:  reflect.TypeOf(login.EncryptionResponseServerboundPacket{}),
		decoder: login.DecodeEncryptionResponseServerboundPacket,
		handler: handlers.HandleEncryptionResponseServerboundPacket,
		ids:     packetIds{protocol1_7_2: 0x01, protocol1_7_6: 0x01, protocol1_8: 0x01, protocol1_9: 0x01, protocol1_9_1: 0x01, protocol1_9_2: 0x01, protocol1_9_3: 0x01, protocol1_10: 0x01, protocol1_11: 0x01, protocol1_11_1: 0x01, protocol1_12: 0x01, protocol1_12_1: 0x01, protocol1_12_2: 0x01, protocol1_13: 0x01, protocol1_13_1: 0x01, protocol1_13_2: 0x01, protocol1_14: 0x01, protocol1_14_1: 0x01, protocol1_14_2: 0x01, protocol1_14_3: 0x01, protocol1_14_4: 0x01, protocol1_15: 0x01, protocol1_15_1: 0x01, protocol1_15_2: 0x01, protocol1_16: 0x01, protocol1_16_1: 0x01, protocol1_16_2: 0x01, protocol1_16_3: 0x01, protocol1_16_4: 0x01, protocol1_17: 0x01, protocol1_17_1: 0x01, protocol1_18: 0x01, protocol1_18_2: 0x01, protocol1_19: 0x01, protocol1_19_1: 0x01, protocol1_19_3: 0x01, protocol1_19_4: 0x01, protocol1_20: 0x01, protocol1_20_2: 0x01, protocol1_20_3: 0x01, protocol1_20_5: 0x01, protocol1_21: 0x01, protocol1_21_2: 0x01, protocol1_21_4: 0x01, protocol1_21_5: 0x01, protocol1_21_6: 0x01, protocol1_21_7: 0x01, protocol1_21_9: 0x01, protocol1_21_11: 0x01, protocol26_1: 0x01, protocol26_2: 0x01, protocol26_3: 0x01},
	},
	// The two packets of 26.4's key exchange. The key sits where the
	// encryption response does on every version before, which 26.4 has no
	// packet for: the row above stops at 26.3 and this one starts after it.
	{
		phase:   types.PhaseLogin,
		packet:  reflect.TypeOf(login.KeyServerboundPacket{}),
		decoder: login.DecodeKeyServerboundPacket,
		handler: handlers.HandleKeyServerboundPacket,
		ids:     packetIds{protocol26_4: 0x01},
	},
	{
		phase:   types.PhaseLogin,
		packet:  reflect.TypeOf(login.OptionsAppliedServerboundPacket{}),
		decoder: login.DecodeOptionsAppliedServerboundPacket,
		handler: handlers.HandleOptionsAppliedServerboundPacket,
		ids:     packetIds{protocol26_4: 0x05},
	},
	{
		phase:   types.PhaseLogin,
		packet:  reflect.TypeOf(login.LoginPluginResponseServerboundPacket{}),
		decoder: login.DecodeLoginPluginResponseServerboundPacket,
		handler: handlers.HandleLoginPluginResponseServerboundPacket,
		ids:     packetIds{protocol1_13: 0x02, protocol1_13_1: 0x02, protocol1_13_2: 0x02, protocol1_14: 0x02, protocol1_14_1: 0x02, protocol1_14_2: 0x02, protocol1_14_3: 0x02, protocol1_14_4: 0x02, protocol1_15: 0x02, protocol1_15_1: 0x02, protocol1_15_2: 0x02, protocol1_16: 0x02, protocol1_16_1: 0x02, protocol1_16_2: 0x02, protocol1_16_3: 0x02, protocol1_16_4: 0x02, protocol1_17: 0x02, protocol1_17_1: 0x02, protocol1_18: 0x02, protocol1_18_2: 0x02, protocol1_19: 0x02, protocol1_19_1: 0x02, protocol1_19_3: 0x02, protocol1_19_4: 0x02, protocol1_20: 0x02, protocol1_20_2: 0x02, protocol1_20_3: 0x02, protocol1_20_5: 0x02, protocol1_21: 0x02, protocol1_21_2: 0x02, protocol1_21_4: 0x02, protocol1_21_5: 0x02, protocol1_21_6: 0x02, protocol1_21_7: 0x02, protocol1_21_9: 0x02, protocol1_21_11: 0x02, protocol26_1: 0x02, protocol26_2: 0x02, protocol26_3: 0x02, protocol26_4: 0x02},
	},
	{
		phase:   types.PhaseLogin,
		packet:  reflect.TypeOf(login.LoginAcknowledgedServerboundPacket{}),
		decoder: login.DecodeLoginAcknowledgedServerboundPacket,
		handler: handlers.HandleLoginAcknowledgedServerboundPacket,
		ids:     packetIds{protocol1_20_2: 0x03, protocol1_20_3: 0x03, protocol1_20_5: 0x03, protocol1_21: 0x03, protocol1_21_2: 0x03, protocol1_21_4: 0x03, protocol1_21_5: 0x03, protocol1_21_6: 0x03, protocol1_21_7: 0x03, protocol1_21_9: 0x03, protocol1_21_11: 0x03, protocol26_1: 0x03, protocol26_2: 0x03, protocol26_3: 0x03, protocol26_4: 0x03},
	},

	{
		phase:   types.PhaseConfiguration,
		packet:  reflect.TypeOf(configuration.AcknowledgeFinishConfigurationServerboundPacket{}),
		decoder: configuration.DecodeAcknowledgeFinishConfigurationServerboundPacket,
		handler: handlers.HandleAcknowledgeFinishConfigurationServerboundPacket,
		ids:     packetIds{protocol1_20_2: 0x02, protocol1_20_3: 0x02, protocol1_20_5: 0x03, protocol1_21: 0x03, protocol1_21_2: 0x03, protocol1_21_4: 0x03, protocol1_21_5: 0x03, protocol1_21_6: 0x03, protocol1_21_7: 0x03, protocol1_21_9: 0x03, protocol1_21_11: 0x03, protocol26_1: 0x03, protocol26_2: 0x03, protocol26_3: 0x03, protocol26_4: 0x03},
	},

	// The same keep alive in both phases that have one, under the id each phase
	// gives it.
	{
		phase:   types.PhaseConfiguration,
		packet:  reflect.TypeOf(serverboundCommon.KeepAliveServerboundPacket{}),
		decoder: serverboundCommon.DecodeKeepAliveServerboundPacket,
		handler: handlers.HandleKeepAliveServerboundPacket,
		ids:     packetIds{protocol1_20_2: 0x03, protocol1_20_3: 0x03, protocol1_20_5: 0x04, protocol1_21: 0x04, protocol1_21_2: 0x04, protocol1_21_4: 0x04, protocol1_21_5: 0x04, protocol1_21_6: 0x04, protocol1_21_7: 0x04, protocol1_21_9: 0x04, protocol1_21_11: 0x04, protocol26_1: 0x04, protocol26_2: 0x04, protocol26_3: 0x04, protocol26_4: 0x04},
	},
	{
		phase:   types.PhasePlay,
		packet:  reflect.TypeOf(serverboundCommon.KeepAliveServerboundPacket{}),
		decoder: serverboundCommon.DecodeKeepAliveServerboundPacket,
		handler: handlers.HandleKeepAliveServerboundPacket,
		ids:     packetIds{protocol1_7_2: 0x00, protocol1_7_6: 0x00, protocol1_8: 0x00, protocol1_9: 0x0B, protocol1_9_1: 0x0B, protocol1_9_2: 0x0B, protocol1_9_3: 0x0B, protocol1_10: 0x0B, protocol1_11: 0x0B, protocol1_11_1: 0x0B, protocol1_12: 0x0C, protocol1_12_1: 0x0B, protocol1_12_2: 0x0B, protocol1_13: 0x0E, protocol1_13_1: 0x0E, protocol1_13_2: 0x0E, protocol1_14: 0x0F, protocol1_14_1: 0x0F, protocol1_14_2: 0x0F, protocol1_14_3: 0x0F, protocol1_14_4: 0x0F, protocol1_15: 0x0F, protocol1_15_1: 0x0F, protocol1_15_2: 0x0F, protocol1_16: 0x10, protocol1_16_1: 0x10, protocol1_16_2: 0x10, protocol1_16_3: 0x10, protocol1_16_4: 0x10, protocol1_17: 0x0F, protocol1_17_1: 0x0F, protocol1_18: 0x0F, protocol1_18_2: 0x0F, protocol1_19: 0x11, protocol1_19_1: 0x12, protocol1_19_3: 0x11, protocol1_19_4: 0x12, protocol1_20: 0x12, protocol1_20_2: 0x14, protocol1_20_3: 0x15, protocol1_20_5: 0x18, protocol1_21: 0x18, protocol1_21_2: 0x1A, protocol1_21_4: 0x1A, protocol1_21_5: 0x1A, protocol1_21_6: 0x1B, protocol1_21_7: 0x1B, protocol1_21_9: 0x1B, protocol1_21_11: 0x1B, protocol26_1: 0x1C, protocol26_2: 0x1C, protocol26_3: 0x1C, protocol26_4: 0x1C},
	},

	// What a joined client sends on its own, none of which needs a reaction
	// from a limbo.
	{
		phase:   types.PhasePlay,
		packet:  reflect.TypeOf(serverboundPlay.AcceptTeleportationServerboundPacket{}),
		decoder: serverboundPlay.DecodeAcceptTeleportationServerboundPacket,
		ids:     packetIds{protocol1_9: 0x00, protocol1_9_1: 0x00, protocol1_9_2: 0x00, protocol1_9_3: 0x00, protocol1_10: 0x00, protocol1_11: 0x00, protocol1_11_1: 0x00, protocol1_12: 0x00, protocol1_12_1: 0x00, protocol1_12_2: 0x00, protocol1_13: 0x00, protocol1_13_1: 0x00, protocol1_13_2: 0x00, protocol1_14: 0x00, protocol1_14_1: 0x00, protocol1_14_2: 0x00, protocol1_14_3: 0x00, protocol1_14_4: 0x00, protocol1_15: 0x00, protocol1_15_1: 0x00, protocol1_15_2: 0x00, protocol1_16: 0x00, protocol1_16_1: 0x00, protocol1_16_2: 0x00, protocol1_16_3: 0x00, protocol1_16_4: 0x00, protocol1_17: 0x00, protocol1_17_1: 0x00, protocol1_18: 0x00, protocol1_18_2: 0x00, protocol1_19: 0x00, protocol1_19_1: 0x00, protocol1_19_3: 0x00, protocol1_19_4: 0x00, protocol1_20: 0x00, protocol1_20_2: 0x00, protocol1_20_3: 0x00, protocol1_20_5: 0x00, protocol1_21: 0x00, protocol1_21_2: 0x00, protocol1_21_4: 0x00, protocol1_21_5: 0x00, protocol1_21_6: 0x00, protocol1_21_7: 0x00, protocol1_21_9: 0x00, protocol1_21_11: 0x00, protocol26_1: 0x00, protocol26_2: 0x00, protocol26_3: 0x00, protocol26_4: 0x00},
	},
	{
		phase:   types.PhasePlay,
		packet:  reflect.TypeOf(serverboundPlay.ClientTickEndServerboundPacket{}),
		decoder: serverboundPlay.DecodeClientTickEndServerboundPacket,
		ids:     packetIds{protocol1_21_2: 0x0B, protocol1_21_4: 0x0B, protocol1_21_5: 0x0B, protocol1_21_6: 0x0C, protocol1_21_7: 0x0C, protocol1_21_9: 0x0C, protocol1_21_11: 0x0C, protocol26_1: 0x0D, protocol26_2: 0x0D, protocol26_3: 0x0D, protocol26_4: 0x0D},
	},
	// The move player packets feed the player sync: what each one reports is
	// recorded and relayed to the other players.
	{
		phase:   types.PhasePlay,
		packet:  reflect.TypeOf(serverboundPlay.MovePlayerPositionServerboundPacket{}),
		decoder: serverboundPlay.DecodeMovePlayerPositionServerboundPacket,
		handler: handlers.HandleMovePlayerPositionServerboundPacket,
		ids:     packetIds{protocol1_7_2: 0x04, protocol1_7_6: 0x04, protocol1_8: 0x04, protocol1_9: 0x0C, protocol1_9_1: 0x0C, protocol1_9_2: 0x0C, protocol1_9_3: 0x0C, protocol1_10: 0x0C, protocol1_11: 0x0C, protocol1_11_1: 0x0C, protocol1_12: 0x0E, protocol1_12_1: 0x0D, protocol1_12_2: 0x0D, protocol1_13: 0x10, protocol1_13_1: 0x10, protocol1_13_2: 0x10, protocol1_14: 0x11, protocol1_14_1: 0x11, protocol1_14_2: 0x11, protocol1_14_3: 0x11, protocol1_14_4: 0x11, protocol1_15: 0x11, protocol1_15_1: 0x11, protocol1_15_2: 0x11, protocol1_16: 0x12, protocol1_16_1: 0x12, protocol1_16_2: 0x12, protocol1_16_3: 0x12, protocol1_16_4: 0x12, protocol1_17: 0x11, protocol1_17_1: 0x11, protocol1_18: 0x11, protocol1_18_2: 0x11, protocol1_19: 0x13, protocol1_19_1: 0x14, protocol1_19_3: 0x13, protocol1_19_4: 0x14, protocol1_20: 0x14, protocol1_20_2: 0x16, protocol1_20_3: 0x17, protocol1_20_5: 0x1A, protocol1_21: 0x1A, protocol1_21_2: 0x1C, protocol1_21_4: 0x1C, protocol1_21_5: 0x1C, protocol1_21_6: 0x1D, protocol1_21_7: 0x1D, protocol1_21_9: 0x1D, protocol1_21_11: 0x1D, protocol26_1: 0x1E, protocol26_2: 0x1E, protocol26_3: 0x1E, protocol26_4: 0x1E},
	},
	{
		phase:   types.PhasePlay,
		packet:  reflect.TypeOf(serverboundPlay.MovePlayerPositionRotationServerboundPacket{}),
		decoder: serverboundPlay.DecodeMovePlayerPositionRotationServerboundPacket,
		handler: handlers.HandleMovePlayerPositionRotationServerboundPacket,
		ids:     packetIds{protocol1_7_2: 0x06, protocol1_7_6: 0x06, protocol1_8: 0x06, protocol1_9: 0x0D, protocol1_9_1: 0x0D, protocol1_9_2: 0x0D, protocol1_9_3: 0x0D, protocol1_10: 0x0D, protocol1_11: 0x0D, protocol1_11_1: 0x0D, protocol1_12: 0x0F, protocol1_12_1: 0x0E, protocol1_12_2: 0x0E, protocol1_13: 0x11, protocol1_13_1: 0x11, protocol1_13_2: 0x11, protocol1_14: 0x12, protocol1_14_1: 0x12, protocol1_14_2: 0x12, protocol1_14_3: 0x12, protocol1_14_4: 0x12, protocol1_15: 0x12, protocol1_15_1: 0x12, protocol1_15_2: 0x12, protocol1_16: 0x13, protocol1_16_1: 0x13, protocol1_16_2: 0x13, protocol1_16_3: 0x13, protocol1_16_4: 0x13, protocol1_17: 0x12, protocol1_17_1: 0x12, protocol1_18: 0x12, protocol1_18_2: 0x12, protocol1_19: 0x14, protocol1_19_1: 0x15, protocol1_19_3: 0x14, protocol1_19_4: 0x15, protocol1_20: 0x15, protocol1_20_2: 0x17, protocol1_20_3: 0x18, protocol1_20_5: 0x1B, protocol1_21: 0x1B, protocol1_21_2: 0x1D, protocol1_21_4: 0x1D, protocol1_21_5: 0x1D, protocol1_21_6: 0x1E, protocol1_21_7: 0x1E, protocol1_21_9: 0x1E, protocol1_21_11: 0x1E, protocol26_1: 0x1F, protocol26_2: 0x1F, protocol26_3: 0x1F, protocol26_4: 0x1F},
	},
	{
		phase:   types.PhasePlay,
		packet:  reflect.TypeOf(serverboundPlay.MovePlayerRotationServerboundPacket{}),
		decoder: serverboundPlay.DecodeMovePlayerRotationServerboundPacket,
		handler: handlers.HandleMovePlayerRotationServerboundPacket,
		ids:     packetIds{protocol1_7_2: 0x05, protocol1_7_6: 0x05, protocol1_8: 0x05, protocol1_9: 0x0E, protocol1_9_1: 0x0E, protocol1_9_2: 0x0E, protocol1_9_3: 0x0E, protocol1_10: 0x0E, protocol1_11: 0x0E, protocol1_11_1: 0x0E, protocol1_12: 0x10, protocol1_12_1: 0x0F, protocol1_12_2: 0x0F, protocol1_13: 0x12, protocol1_13_1: 0x12, protocol1_13_2: 0x12, protocol1_14: 0x13, protocol1_14_1: 0x13, protocol1_14_2: 0x13, protocol1_14_3: 0x13, protocol1_14_4: 0x13, protocol1_15: 0x13, protocol1_15_1: 0x13, protocol1_15_2: 0x13, protocol1_16: 0x14, protocol1_16_1: 0x14, protocol1_16_2: 0x14, protocol1_16_3: 0x14, protocol1_16_4: 0x14, protocol1_17: 0x13, protocol1_17_1: 0x13, protocol1_18: 0x13, protocol1_18_2: 0x13, protocol1_19: 0x15, protocol1_19_1: 0x16, protocol1_19_3: 0x15, protocol1_19_4: 0x16, protocol1_20: 0x16, protocol1_20_2: 0x18, protocol1_20_3: 0x19, protocol1_20_5: 0x1C, protocol1_21: 0x1C, protocol1_21_2: 0x1E, protocol1_21_4: 0x1E, protocol1_21_5: 0x1E, protocol1_21_6: 0x1F, protocol1_21_7: 0x1F, protocol1_21_9: 0x1F, protocol1_21_11: 0x1F, protocol26_1: 0x20, protocol26_2: 0x20, protocol26_3: 0x20, protocol26_4: 0x20},
	},
	{
		phase:   types.PhasePlay,
		packet:  reflect.TypeOf(serverboundPlay.MovePlayerStatusServerboundPacket{}),
		decoder: serverboundPlay.DecodeMovePlayerStatusServerboundPacket,
		handler: handlers.HandleMovePlayerStatusServerboundPacket,
		ids:     packetIds{protocol1_7_2: 0x03, protocol1_7_6: 0x03, protocol1_8: 0x03, protocol1_9: 0x0F, protocol1_9_1: 0x0F, protocol1_9_2: 0x0F, protocol1_9_3: 0x0F, protocol1_10: 0x0F, protocol1_11: 0x0F, protocol1_11_1: 0x0F, protocol1_12: 0x0D, protocol1_12_1: 0x0C, protocol1_12_2: 0x0C, protocol1_13: 0x0F, protocol1_13_1: 0x0F, protocol1_13_2: 0x0F, protocol1_14: 0x14, protocol1_14_1: 0x14, protocol1_14_2: 0x14, protocol1_14_3: 0x14, protocol1_14_4: 0x14, protocol1_15: 0x14, protocol1_15_1: 0x14, protocol1_15_2: 0x14, protocol1_16: 0x15, protocol1_16_1: 0x15, protocol1_16_2: 0x15, protocol1_16_3: 0x15, protocol1_16_4: 0x15, protocol1_17: 0x14, protocol1_17_1: 0x14, protocol1_18: 0x14, protocol1_18_2: 0x14, protocol1_19: 0x16, protocol1_19_1: 0x17, protocol1_19_3: 0x16, protocol1_19_4: 0x17, protocol1_20: 0x17, protocol1_20_2: 0x19, protocol1_20_3: 0x1A, protocol1_20_5: 0x1D, protocol1_21: 0x1D, protocol1_21_2: 0x1F, protocol1_21_4: 0x1F, protocol1_21_5: 0x1F, protocol1_21_6: 0x20, protocol1_21_7: 0x20, protocol1_21_9: 0x20, protocol1_21_11: 0x20, protocol26_1: 0x21, protocol26_2: 0x21, protocol26_3: 0x21, protocol26_4: 0x21},
	},
	// The player command packet sits right in front of the player input at
	// every version. It is where sprinting is reported, and below 1.21.6
	// sneaking too.
	{
		phase:   types.PhasePlay,
		packet:  reflect.TypeOf(serverboundPlay.PlayerCommandServerboundPacket{}),
		decoder: serverboundPlay.DecodePlayerCommandServerboundPacket,
		handler: handlers.HandlePlayerCommandServerboundPacket,
		ids:     packetIds{protocol1_7_2: 0x0B, protocol1_7_6: 0x0B, protocol1_8: 0x0B, protocol1_9: 0x14, protocol1_9_1: 0x14, protocol1_9_2: 0x14, protocol1_9_3: 0x14, protocol1_10: 0x14, protocol1_11: 0x14, protocol1_11_1: 0x14, protocol1_12: 0x15, protocol1_12_1: 0x15, protocol1_12_2: 0x15, protocol1_13: 0x19, protocol1_13_1: 0x19, protocol1_13_2: 0x19, protocol1_14: 0x1B, protocol1_14_1: 0x1B, protocol1_14_2: 0x1B, protocol1_14_3: 0x1B, protocol1_14_4: 0x1B, protocol1_15: 0x1B, protocol1_15_1: 0x1B, protocol1_15_2: 0x1B, protocol1_16: 0x1C, protocol1_16_1: 0x1C, protocol1_16_2: 0x1C, protocol1_16_3: 0x1C, protocol1_16_4: 0x1C, protocol1_17: 0x1B, protocol1_17_1: 0x1B, protocol1_18: 0x1B, protocol1_18_2: 0x1B, protocol1_19: 0x1D, protocol1_19_1: 0x1E, protocol1_19_3: 0x1D, protocol1_19_4: 0x1E, protocol1_20: 0x1E, protocol1_20_2: 0x21, protocol1_20_3: 0x22, protocol1_20_5: 0x25, protocol1_21: 0x25, protocol1_21_2: 0x27, protocol1_21_4: 0x28, protocol1_21_5: 0x28, protocol1_21_6: 0x29, protocol1_21_7: 0x29, protocol1_21_9: 0x29, protocol1_21_11: 0x29, protocol26_1: 0x2A, protocol26_2: 0x2A, protocol26_3: 0x2A, protocol26_4: 0x2A},
	},
	{
		phase:   types.PhasePlay,
		packet:  reflect.TypeOf(serverboundPlay.PlayerInputServerboundPacket{}),
		decoder: serverboundPlay.DecodePlayerInputServerboundPacket,
		handler: handlers.HandlePlayerInputServerboundPacket,
		ids:     packetIds{protocol1_7_2: 0x0C, protocol1_7_6: 0x0C, protocol1_8: 0x0C, protocol1_9: 0x15, protocol1_9_1: 0x15, protocol1_9_2: 0x15, protocol1_9_3: 0x15, protocol1_10: 0x15, protocol1_11: 0x15, protocol1_11_1: 0x15, protocol1_12: 0x16, protocol1_12_1: 0x16, protocol1_12_2: 0x16, protocol1_13: 0x1A, protocol1_13_1: 0x1A, protocol1_13_2: 0x1A, protocol1_14: 0x1C, protocol1_14_1: 0x1C, protocol1_14_2: 0x1C, protocol1_14_3: 0x1C, protocol1_14_4: 0x1C, protocol1_15: 0x1C, protocol1_15_1: 0x1C, protocol1_15_2: 0x1C, protocol1_16: 0x1D, protocol1_16_1: 0x1D, protocol1_16_2: 0x1D, protocol1_16_3: 0x1D, protocol1_16_4: 0x1D, protocol1_17: 0x1C, protocol1_17_1: 0x1C, protocol1_18: 0x1C, protocol1_18_2: 0x1C, protocol1_19: 0x1E, protocol1_19_1: 0x1F, protocol1_19_3: 0x1E, protocol1_19_4: 0x1F, protocol1_20: 0x1F, protocol1_20_2: 0x22, protocol1_20_3: 0x23, protocol1_20_5: 0x26, protocol1_21: 0x26, protocol1_21_2: 0x28, protocol1_21_4: 0x29, protocol1_21_5: 0x29, protocol1_21_6: 0x2A, protocol1_21_7: 0x2A, protocol1_21_9: 0x2A, protocol1_21_11: 0x2A, protocol26_1: 0x2B, protocol26_2: 0x2B, protocol26_3: 0x2B, protocol26_4: 0x2B},
	},
	// 26.3 has no swing packet: the punch is what it sends instead, with no
	// hand, and the ids below 26.3 are the swing's, which the 26.2 step
	// rewrites into it.
	{
		phase:   types.PhasePlay,
		packet:  reflect.TypeOf(serverboundPlay.PunchServerboundPacket{}),
		decoder: serverboundPlay.DecodePunchServerboundPacket,
		handler: handlers.HandlePunchServerboundPacket,
		ids:     packetIds{protocol1_7_2: 0x0A, protocol1_7_6: 0x0A, protocol1_8: 0x0A, protocol1_9: 0x1A, protocol1_9_1: 0x1A, protocol1_9_2: 0x1A, protocol1_9_3: 0x1A, protocol1_10: 0x1A, protocol1_11: 0x1A, protocol1_11_1: 0x1A, protocol1_12: 0x1D, protocol1_12_1: 0x1D, protocol1_12_2: 0x1D, protocol1_13: 0x27, protocol1_13_1: 0x27, protocol1_13_2: 0x27, protocol1_14: 0x2A, protocol1_14_1: 0x2A, protocol1_14_2: 0x2A, protocol1_14_3: 0x2A, protocol1_14_4: 0x2A, protocol1_15: 0x2A, protocol1_15_1: 0x2A, protocol1_15_2: 0x2A, protocol1_16: 0x2B, protocol1_16_1: 0x2B, protocol1_16_2: 0x2C, protocol1_16_3: 0x2C, protocol1_16_4: 0x2C, protocol1_17: 0x2C, protocol1_17_1: 0x2C, protocol1_18: 0x2C, protocol1_18_2: 0x2C, protocol1_19: 0x2E, protocol1_19_1: 0x2F, protocol1_19_3: 0x2F, protocol1_19_4: 0x2F, protocol1_20: 0x2F, protocol1_20_2: 0x32, protocol1_20_3: 0x33, protocol1_20_5: 0x36, protocol1_21: 0x36, protocol1_21_2: 0x38, protocol1_21_4: 0x3A, protocol1_21_5: 0x3B, protocol1_21_6: 0x3C, protocol1_21_7: 0x3C, protocol1_21_9: 0x3C, protocol1_21_11: 0x3C, protocol26_1: 0x3F, protocol26_2: 0x3F, protocol26_3: 0x2E, protocol26_4: 0x2E},
	},
	{
		phase:   types.PhasePlay,
		packet:  reflect.TypeOf(serverboundPlay.PlayerLoadedServerboundPacket{}),
		decoder: serverboundPlay.DecodePlayerLoadedServerboundPacket,
		ids:     packetIds{protocol1_21_4: 0x2A, protocol1_21_5: 0x2A, protocol1_21_6: 0x2B, protocol1_21_7: 0x2B, protocol1_21_9: 0x2B, protocol1_21_11: 0x2B, protocol26_1: 0x2C, protocol26_2: 0x2C, protocol26_3: 0x2C, protocol26_4: 0x2C},
	},
}

// clientboundPackets is every packet the server writes.
//
// 26.3 numbers every play packet this server sends but the add entity one
// lower than 26.4 does: 26.4 put the add entity motion packet at 0x02,
// behind the add entity and in front of everything else. The configuration
// and status phases are numbered alike, and so is the login phase for the
// packets the two share, though 26.4 calls the set compression packet setup
// compression; its key packet at 0x01 and its apply options packet at 0x06
// are rows of their own, and the encryption request has no id there. 26.2
// numbers every play packet this server sends from the game event on
// one lower than 26.3 does, and the rotate head, the chunk cache centre and
// the entity metadata two lower: 26.3 added the transient block in front
// of the game event and the post effects further along, and put the swing
// animation at 0x7B behind everything else, which 26.2 has no packet for
// and reads as the animate packet at 0x02 -- so the ids below 26.3 in that
// row are the animate's, and the 26.3 step rewrites the body into its
// shape. In the configuration phase 26.3 put the post effects in front of
// the tags, so 26.2 reads those one lower; the login and status phases are
// numbered alike. 1.21.4 numbers every play packet after the add entity one higher than
// 1.21.5 does: 1.21.5 is where the add experience orb packet, 0x02, was
// retired, and everything registered after it moved down. Outside the play
// phase the two agree. 1.21.2 numbers everything as 1.21.4 does: 1.21.4
// added no clientbound packet in front of any this server sends. 1.21 numbers
// the play packets this server sends lower than 1.21.2 does: by one from the
// game event on, since 1.21.2 is where the entity position sync landed, at
// 0x20, and by more further along, where 1.21.2's minecart, player rotation
// and recipe book packets fall in between. The add entity and animate
// packets in front of all of them agree. Outside the play phase 1.21 agrees
// with 1.21.2 too, though the login success goes by another name there --
// the game profile packet -- under the same id. 1.20.5 numbers everything as
// 1.21 does: the two clientbound packets 1.21 added, the custom report
// details and the server links, went in at the end of the play and
// configuration phases, behind everything this server sends. 1.20.3 has no
// cookies and no transfer, which 1.20.5 put in front of most of what this
// server sends: the play phase sits two lower from the game event on and
// three from the teleport, and the configuration phase one lower from the
// finish on, with the registry data two lower and the tags four. The login
// phase is numbered alike, since the cookie request went in at its end.
// 1.20.2 sits two lower than 1.20.3 through the play phase from the rotate
// head on -- 1.20.3 added the reset score packet at 0x42 and split the
// resource pack packet in two -- and one lower for the tags alone in the
// configuration phase, for the same split. The login phase is numbered alike.
// 1.20 numbers the play phase its own way: it still has the add player packet
// at 0x03, which 1.20.2 retired and which the add entity packet goes out as
// on 1.20, so the animate sits one higher; 1.20.2 added the two chunk batch
// packets in front of the game event, the pong response in front of the
// player list, and the start configuration in front of the teleport, so
// everything from the game event on sits one lower, from the player list on
// two, and the teleport three. 1.20 has no configuration phase, so the tags
// are a play packet there, at 0x6E behind everything else this server sends,
// and the registry data and the finish configuration have no id at all: the
// registries travel inside the play login. 1.19.4 is numbered as 1.20 is in
// every phase, absences included: 1.20 added no packet and retired none, in
// either direction. The login phase is numbered alike. 1.19.3 numbers the
// play phase its own way, absences included: 1.19.4 put the bundle delimiter
// at 0x00 in front of everything, and added the chunk biomes, the damage
// event and the hurt animation, so the add player and the animate sit one
// lower, everything from the game event to the teleport four, and the tags
// four as well, at 0x6A. The login phase is numbered alike. 1.19.1 numbers
// the play phase its own way as well: 1.19.3 retired the chat preview at
// 0x0C, the chat header and the chat preview display, and added the
// disguised chat and the enabled features, so the add player and the
// animate sit alike, the game event, the keep alive, the chunk and the login
// one higher, and everything from the player list to the tags, at 0x6B, two
// higher. The player list is one packet on 1.19.1, at 0x37, which both the
// remove and the update go out as, under actions of their own, and the
// 1.19.3 step rewrites each into its shape. The login phase is numbered
// alike. 1.19 numbers the play phase its own way below that: 1.19.1 added
// the custom chat completions at 0x15, the delete chat at 0x18 and the chat
// header at 0x32, so the add player and the animate sit alike, the game
// event, the keep alive, the chunk and the login two lower, and everything
// from the player list -- one packet on 1.19 as on 1.19.1, at 0x34 -- to the
// tags, at 0x68, three lower. The login phase is numbered alike. 1.18.2
// numbers the play phase its own way below that: it still has the add mob,
// the add painting and the add vibration signal packets, at 0x02, 0x03 and
// 0x05, which 1.19 retired -- the first two folded into the add entity --
// and the chat at 0x0F, which 1.19 split into the player chat at 0x30 and
// the system chat at 0x5F, and 1.19 added the chat preview at 0x0C, the
// server data at 0x3F and the chat preview display at 0x4B. So the add
// player sits two higher, at 0x04, and the animate three; the keep alive,
// the chunk and the login three higher; the player list -- one packet on
// 1.18.2 as on 1.19, at 0x36 -- the player position, the remove entities
// and the rotate head two higher; the chunk cache centre and the spawn
// position one higher; the entity metadata alike at 0x4D; and the teleport
// and the tags, at 0x67, one lower. The login phase is numbered alike. 1.18
// numbers every phase as 1.18.2 does, the two jars' registrations being the
// same list in the same order. 1.17.1 numbers every phase as 1.18 does but
// for the end of the play phase: 1.18 added the simulation distance at
// 0x57, so the teleport and the tags are one lower on 1.17.1, at 0x61 and
// 0x66, and the chunk keeps 0x22 under its older name, with the light
// update beside it at 0x25. 1.17 numbers every phase as 1.17.1 does, the two
// jars' registrations being the same list in the same order, the light
// update included. 1.16.4 numbers the play phase its own way below that:
// 1.17 added the vibration signal at 0x05, retired the container
// acknowledgement for the ping further along, split the world border, the
// combat and the title packets into a packet for each thing they said, and
// added the clear titles and the action bar. So the add player sits alike
// and the animate one lower, at 0x05; the keep alive, the chunk, the light
// update and the login two lower; the player list -- at 0x32 -- the player
// position, the remove entities and the rotate head four lower; the chunk
// cache centre, the spawn position and the entity metadata nine lower; and
// the teleport and the tags, at 0x5B, eleven lower. The login phase is
// numbered alike. 1.16.3 and 1.16.2 number every phase as 1.16.4 does.
// 1.16.1 sits one higher from 0x0F to 0x3B: it still has the chunk blocks
// update at 0x0F, which 1.16.2 retired for the section blocks update at
// 0x3B, so the keep alive, the chunk, the light update, the login, the
// player list, the player position, the remove entities and the rotate head
// are one higher and everything on either side of that stretch sits alike.
// 1.16 numbers every phase as 1.16.1 does. 1.15.2 sits one higher than 1.16
// from 0x02 on: it still has the add global entity there, which 1.16
// retired. Its spawn position is at 0x4E, where 1.16 moved it up to 0x42, so
// what 1.16 numbers between the two -- the entity metadata, of what this
// server sends -- is numbered alike, and the teleport and the tags behind
// them one higher again. 1.15.1 and 1.15 number every phase as 1.15.2 does.
// 1.14.4 sits one lower than 1.15 from 0x09 on: its block break
// acknowledgement is the last packet of the phase, at 0x5C, where 1.15 moved
// it up to 0x08 among the other block packets, in front of everything this
// server sends but the add player and the animate. 1.14.3 numbers what this
// server sends as 1.14.4 does: that acknowledgement is what 1.14.4 added,
// and behind everything else, so 1.14.3's phase ends one packet sooner.
// 1.14.2 numbers every phase as 1.14.3 does: the two register the same
// packets in the same order. 1.14.1 numbers every phase as 1.14.2 does: the
// two jars' connection protocol is one class byte for byte. 1.14 numbers
// every phase as 1.14.1 does: the two register the same packets in the same
// order. 1.13.2 numbers the play phase its own way below that: 1.14 retired
// four of 1.13.2's packets -- the use bed among them -- and added ten, the
// light update and the chunk cache centre among them, neither of which
// 1.13.2 has an id for. So the add player and the animate sit alike, the
// keep alive and the chunk one higher, at 0x21 and 0x22 -- where 1.13.2
// reads the chunk and its light as the one packet, the chunk with section
// light below -- and the login alike again; the player list, at 0x30, and
// the player position three lower; the remove entities and the rotate head
// two lower; the entity metadata and the spawn position four lower; and the
// teleport and the tags, at 0x55, six lower.
// The login phase is numbered alike. 1.13.1 numbers every phase as 1.13.2
// does, and 1.13 as 1.13.1 does: the three register the same packets in the
// same order. 1.12.2 numbers the play phase its own way below them: 1.13
// added the command tree and the tag query answer in front of the keep
// alive, which sits two lower, as do the chunk -- the chunk with section
// light, as on 1.13 -- and the login; the face player in front of the player
// position, which sits three lower, as do the remove entities, the rotate
// head, the entity metadata and the spawn position; and the sound stop in
// front of the teleport, which sits four lower. 1.13 also added the recipes
// and the tags at the end of the phase, and 1.12.2 has no tags packet at all,
// nor a login plugin request: the two absences at the very bottom of the
// chain. The rest of the login phase and the status are numbered alike.
// 1.12.1 numbers every phase as 1.12.2 does. 1.12 is where the craft recipe
// response is not yet: 1.12.1 added it in front of the player info, so the
// player info, the player position, the remove entities, the rotate head,
// the entity metadata, the spawn position and the teleport sit one lower on
// 1.12, and the packets in front of it where 1.12.1 has them. The status and
// the login phases are numbered alike. 1.11.1 numbers the play phase one
// more way below that: 1.12 put the base of the entity moves -- the one
// with no move in it -- in front of its three moves, where 1.11.1 registers
// it behind them, which changes no id this server sends; added the unlock
// recipes in front of the remove entities, which sits one lower on 1.11.1,
// as does the rotate head; and added the advancement tab selection in front
// of the entity metadata, which sits two lower, as do the spawn position
// and the teleport. The add player, the animate, the keep alive, the chunk,
// the login, the player list and the player position sit where 1.12 has
// them, and the status and the login phases are numbered alike. 1.11
// numbers every phase as 1.11.1 does, and so does 1.10, and 1.9.3, and 1.9.2
// but for the ids from 0x47 up, and 1.9.1 and 1.9 as 1.9.2 does. 1.8 numbers
// the play phase its own way at the very bottom, read off its jar's
// registrations: the keep alive at 0x00, the login at 0x01, the spawn
// position at 0x05, the player position at 0x08, the animate at 0x0B, the
// spawn player at 0x0C, the remove entities at 0x13, the teleport at 0x18,
// the rotate head at 0x19, the entity metadata at 0x1C and the player list
// at 0x38. The chunk goes out to 1.8 as its map chunk bulk at 0x26 rather
// than its chunk data at 0x21, the bulk being the packet that loads a chunk
// whatever is in it: see the 1.9 step's transformers. The status and the
// login phases are numbered alike.
var clientboundPackets = []clientboundPacket{
	// Answered on protocol zero as well, for the same reason the requests are
	// read there: a client on a version this server does not speak still gets an
	// answer, and works out from the version in it that it cannot join.
	{
		phase:  types.PhaseStatus,
		packet: reflect.TypeOf(clientboundStatus.StatusResponseClientboundPacket{}),
		ids:    packetIds{protocolZero: 0x00, protocol1_7_2: 0x00, protocol1_7_6: 0x00, protocol1_8: 0x00, protocol1_9: 0x00, protocol1_9_1: 0x00, protocol1_9_2: 0x00, protocol1_9_3: 0x00, protocol1_10: 0x00, protocol1_11: 0x00, protocol1_11_1: 0x00, protocol1_12: 0x00, protocol1_12_1: 0x00, protocol1_12_2: 0x00, protocol1_13: 0x00, protocol1_13_1: 0x00, protocol1_13_2: 0x00, protocol1_14: 0x00, protocol1_14_1: 0x00, protocol1_14_2: 0x00, protocol1_14_3: 0x00, protocol1_14_4: 0x00, protocol1_15: 0x00, protocol1_15_1: 0x00, protocol1_15_2: 0x00, protocol1_16: 0x00, protocol1_16_1: 0x00, protocol1_16_2: 0x00, protocol1_16_3: 0x00, protocol1_16_4: 0x00, protocol1_17: 0x00, protocol1_17_1: 0x00, protocol1_18: 0x00, protocol1_18_2: 0x00, protocol1_19: 0x00, protocol1_19_1: 0x00, protocol1_19_3: 0x00, protocol1_19_4: 0x00, protocol1_20: 0x00, protocol1_20_2: 0x00, protocol1_20_3: 0x00, protocol1_20_5: 0x00, protocol1_21: 0x00, protocol1_21_2: 0x00, protocol1_21_4: 0x00, protocol1_21_5: 0x00, protocol1_21_6: 0x00, protocol1_21_7: 0x00, protocol1_21_9: 0x00, protocol1_21_11: 0x00, protocol26_1: 0x00, protocol26_2: 0x00, protocol26_3: 0x00, protocol26_4: 0x00},
	},
	{
		phase:  types.PhaseStatus,
		packet: reflect.TypeOf(clientboundStatus.PongResponseClientboundPacket{}),
		ids:    packetIds{protocolZero: 0x01, protocol1_7_2: 0x01, protocol1_7_6: 0x01, protocol1_8: 0x01, protocol1_9: 0x01, protocol1_9_1: 0x01, protocol1_9_2: 0x01, protocol1_9_3: 0x01, protocol1_10: 0x01, protocol1_11: 0x01, protocol1_11_1: 0x01, protocol1_12: 0x01, protocol1_12_1: 0x01, protocol1_12_2: 0x01, protocol1_13: 0x01, protocol1_13_1: 0x01, protocol1_13_2: 0x01, protocol1_14: 0x01, protocol1_14_1: 0x01, protocol1_14_2: 0x01, protocol1_14_3: 0x01, protocol1_14_4: 0x01, protocol1_15: 0x01, protocol1_15_1: 0x01, protocol1_15_2: 0x01, protocol1_16: 0x01, protocol1_16_1: 0x01, protocol1_16_2: 0x01, protocol1_16_3: 0x01, protocol1_16_4: 0x01, protocol1_17: 0x01, protocol1_17_1: 0x01, protocol1_18: 0x01, protocol1_18_2: 0x01, protocol1_19: 0x01, protocol1_19_1: 0x01, protocol1_19_3: 0x01, protocol1_19_4: 0x01, protocol1_20: 0x01, protocol1_20_2: 0x01, protocol1_20_3: 0x01, protocol1_20_5: 0x01, protocol1_21: 0x01, protocol1_21_2: 0x01, protocol1_21_4: 0x01, protocol1_21_5: 0x01, protocol1_21_6: 0x01, protocol1_21_7: 0x01, protocol1_21_9: 0x01, protocol1_21_11: 0x01, protocol26_1: 0x01, protocol26_2: 0x01, protocol26_3: 0x01, protocol26_4: 0x01},
	},

	{
		phase:  types.PhaseLogin,
		packet: reflect.TypeOf(clientboundLogin.DisconnectClientboundPacket{}),
		ids:    packetIds{protocol1_7_2: 0x00, protocol1_7_6: 0x00, protocol1_8: 0x00, protocol1_9: 0x00, protocol1_9_1: 0x00, protocol1_9_2: 0x00, protocol1_9_3: 0x00, protocol1_10: 0x00, protocol1_11: 0x00, protocol1_11_1: 0x00, protocol1_12: 0x00, protocol1_12_1: 0x00, protocol1_12_2: 0x00, protocol1_13: 0x00, protocol1_13_1: 0x00, protocol1_13_2: 0x00, protocol1_14: 0x00, protocol1_14_1: 0x00, protocol1_14_2: 0x00, protocol1_14_3: 0x00, protocol1_14_4: 0x00, protocol1_15: 0x00, protocol1_15_1: 0x00, protocol1_15_2: 0x00, protocol1_16: 0x00, protocol1_16_1: 0x00, protocol1_16_2: 0x00, protocol1_16_3: 0x00, protocol1_16_4: 0x00, protocol1_17: 0x00, protocol1_17_1: 0x00, protocol1_18: 0x00, protocol1_18_2: 0x00, protocol1_19: 0x00, protocol1_19_1: 0x00, protocol1_19_3: 0x00, protocol1_19_4: 0x00, protocol1_20: 0x00, protocol1_20_2: 0x00, protocol1_20_3: 0x00, protocol1_20_5: 0x00, protocol1_21: 0x00, protocol1_21_2: 0x00, protocol1_21_4: 0x00, protocol1_21_5: 0x00, protocol1_21_6: 0x00, protocol1_21_7: 0x00, protocol1_21_9: 0x00, protocol1_21_11: 0x00, protocol26_1: 0x00, protocol26_2: 0x00, protocol26_3: 0x00, protocol26_4: 0x00},
	},
	{
		phase:  types.PhaseLogin,
		packet: reflect.TypeOf(clientboundLogin.EncryptionRequestClientboundPacket{}),
		ids:    packetIds{protocol1_7_2: 0x01, protocol1_7_6: 0x01, protocol1_8: 0x01, protocol1_9: 0x01, protocol1_9_1: 0x01, protocol1_9_2: 0x01, protocol1_9_3: 0x01, protocol1_10: 0x01, protocol1_11: 0x01, protocol1_11_1: 0x01, protocol1_12: 0x01, protocol1_12_1: 0x01, protocol1_12_2: 0x01, protocol1_13: 0x01, protocol1_13_1: 0x01, protocol1_13_2: 0x01, protocol1_14: 0x01, protocol1_14_1: 0x01, protocol1_14_2: 0x01, protocol1_14_3: 0x01, protocol1_14_4: 0x01, protocol1_15: 0x01, protocol1_15_1: 0x01, protocol1_15_2: 0x01, protocol1_16: 0x01, protocol1_16_1: 0x01, protocol1_16_2: 0x01, protocol1_16_3: 0x01, protocol1_16_4: 0x01, protocol1_17: 0x01, protocol1_17_1: 0x01, protocol1_18: 0x01, protocol1_18_2: 0x01, protocol1_19: 0x01, protocol1_19_1: 0x01, protocol1_19_3: 0x01, protocol1_19_4: 0x01, protocol1_20: 0x01, protocol1_20_2: 0x01, protocol1_20_3: 0x01, protocol1_20_5: 0x01, protocol1_21: 0x01, protocol1_21_2: 0x01, protocol1_21_4: 0x01, protocol1_21_5: 0x01, protocol1_21_6: 0x01, protocol1_21_7: 0x01, protocol1_21_9: 0x01, protocol1_21_11: 0x01, protocol26_1: 0x01, protocol26_2: 0x01, protocol26_3: 0x01},
	},
	// 26.4's key packet, under the id the encryption request has on every
	// version before, and its apply options packet at the end of the phase.
	{
		phase:  types.PhaseLogin,
		packet: reflect.TypeOf(clientboundLogin.KeyClientboundPacket{}),
		ids:    packetIds{protocol26_4: 0x01},
	},
	{
		phase:  types.PhaseLogin,
		packet: reflect.TypeOf(clientboundLogin.ApplyOptionsClientboundPacket{}),
		ids:    packetIds{protocol26_4: 0x06},
	},
	{
		phase:  types.PhaseLogin,
		packet: reflect.TypeOf(clientboundLogin.LoginSuccessClientboundPacket{}),
		ids:    packetIds{protocol1_7_2: 0x02, protocol1_7_6: 0x02, protocol1_8: 0x02, protocol1_9: 0x02, protocol1_9_1: 0x02, protocol1_9_2: 0x02, protocol1_9_3: 0x02, protocol1_10: 0x02, protocol1_11: 0x02, protocol1_11_1: 0x02, protocol1_12: 0x02, protocol1_12_1: 0x02, protocol1_12_2: 0x02, protocol1_13: 0x02, protocol1_13_1: 0x02, protocol1_13_2: 0x02, protocol1_14: 0x02, protocol1_14_1: 0x02, protocol1_14_2: 0x02, protocol1_14_3: 0x02, protocol1_14_4: 0x02, protocol1_15: 0x02, protocol1_15_1: 0x02, protocol1_15_2: 0x02, protocol1_16: 0x02, protocol1_16_1: 0x02, protocol1_16_2: 0x02, protocol1_16_3: 0x02, protocol1_16_4: 0x02, protocol1_17: 0x02, protocol1_17_1: 0x02, protocol1_18: 0x02, protocol1_18_2: 0x02, protocol1_19: 0x02, protocol1_19_1: 0x02, protocol1_19_3: 0x02, protocol1_19_4: 0x02, protocol1_20: 0x02, protocol1_20_2: 0x02, protocol1_20_3: 0x02, protocol1_20_5: 0x02, protocol1_21: 0x02, protocol1_21_2: 0x02, protocol1_21_4: 0x02, protocol1_21_5: 0x02, protocol1_21_6: 0x02, protocol1_21_7: 0x02, protocol1_21_9: 0x02, protocol1_21_11: 0x02, protocol26_1: 0x02, protocol26_2: 0x02, protocol26_3: 0x02, protocol26_4: 0x02},
	},
	{
		phase:  types.PhaseLogin,
		packet: reflect.TypeOf(clientboundLogin.SetCompressionClientboundPacket{}),
		ids:    packetIds{protocol1_8: 0x03, protocol1_9: 0x03, protocol1_9_1: 0x03, protocol1_9_2: 0x03, protocol1_9_3: 0x03, protocol1_10: 0x03, protocol1_11: 0x03, protocol1_11_1: 0x03, protocol1_12: 0x03, protocol1_12_1: 0x03, protocol1_12_2: 0x03, protocol1_13: 0x03, protocol1_13_1: 0x03, protocol1_13_2: 0x03, protocol1_14: 0x03, protocol1_14_1: 0x03, protocol1_14_2: 0x03, protocol1_14_3: 0x03, protocol1_14_4: 0x03, protocol1_15: 0x03, protocol1_15_1: 0x03, protocol1_15_2: 0x03, protocol1_16: 0x03, protocol1_16_1: 0x03, protocol1_16_2: 0x03, protocol1_16_3: 0x03, protocol1_16_4: 0x03, protocol1_17: 0x03, protocol1_17_1: 0x03, protocol1_18: 0x03, protocol1_18_2: 0x03, protocol1_19: 0x03, protocol1_19_1: 0x03, protocol1_19_3: 0x03, protocol1_19_4: 0x03, protocol1_20: 0x03, protocol1_20_2: 0x03, protocol1_20_3: 0x03, protocol1_20_5: 0x03, protocol1_21: 0x03, protocol1_21_2: 0x03, protocol1_21_4: 0x03, protocol1_21_5: 0x03, protocol1_21_6: 0x03, protocol1_21_7: 0x03, protocol1_21_9: 0x03, protocol1_21_11: 0x03, protocol26_1: 0x03, protocol26_2: 0x03, protocol26_3: 0x03, protocol26_4: 0x03},
	},
	{
		phase:  types.PhaseLogin,
		packet: reflect.TypeOf(clientboundLogin.LoginPluginRequestClientboundPacket{}),
		ids:    packetIds{protocol1_13: 0x04, protocol1_13_1: 0x04, protocol1_13_2: 0x04, protocol1_14: 0x04, protocol1_14_1: 0x04, protocol1_14_2: 0x04, protocol1_14_3: 0x04, protocol1_14_4: 0x04, protocol1_15: 0x04, protocol1_15_1: 0x04, protocol1_15_2: 0x04, protocol1_16: 0x04, protocol1_16_1: 0x04, protocol1_16_2: 0x04, protocol1_16_3: 0x04, protocol1_16_4: 0x04, protocol1_17: 0x04, protocol1_17_1: 0x04, protocol1_18: 0x04, protocol1_18_2: 0x04, protocol1_19: 0x04, protocol1_19_1: 0x04, protocol1_19_3: 0x04, protocol1_19_4: 0x04, protocol1_20: 0x04, protocol1_20_2: 0x04, protocol1_20_3: 0x04, protocol1_20_5: 0x04, protocol1_21: 0x04, protocol1_21_2: 0x04, protocol1_21_4: 0x04, protocol1_21_5: 0x04, protocol1_21_6: 0x04, protocol1_21_7: 0x04, protocol1_21_9: 0x04, protocol1_21_11: 0x04, protocol26_1: 0x04, protocol26_2: 0x04, protocol26_3: 0x04, protocol26_4: 0x04},
	},

	// The server's brand, which only 26.4 is sent: see
	// ProtocolVersion.ExpectsServerBrand. The packet is older than that, but a
	// version this server never sends it to has no id to send it under.
	{
		phase:  types.PhaseConfiguration,
		packet: reflect.TypeOf(clientboundConfiguration.CustomPayloadClientboundPacket{}),
		ids:    packetIds{protocol26_4: 0x01},
	},
	{
		phase:  types.PhaseConfiguration,
		packet: reflect.TypeOf(clientboundConfiguration.FinishConfigurationClientboundPacket{}),
		ids:    packetIds{protocol1_20_2: 0x02, protocol1_20_3: 0x02, protocol1_20_5: 0x03, protocol1_21: 0x03, protocol1_21_2: 0x03, protocol1_21_4: 0x03, protocol1_21_5: 0x03, protocol1_21_6: 0x03, protocol1_21_7: 0x03, protocol1_21_9: 0x03, protocol1_21_11: 0x03, protocol26_1: 0x03, protocol26_2: 0x03, protocol26_3: 0x03, protocol26_4: 0x03},
	},
	{
		phase:  types.PhaseConfiguration,
		packet: reflect.TypeOf(clientboundCommon.KeepAliveClientboundPacket{}),
		ids:    packetIds{protocol1_20_2: 0x03, protocol1_20_3: 0x03, protocol1_20_5: 0x04, protocol1_21: 0x04, protocol1_21_2: 0x04, protocol1_21_4: 0x04, protocol1_21_5: 0x04, protocol1_21_6: 0x04, protocol1_21_7: 0x04, protocol1_21_9: 0x04, protocol1_21_11: 0x04, protocol26_1: 0x04, protocol26_2: 0x04, protocol26_3: 0x04, protocol26_4: 0x04},
	},
	{
		phase:  types.PhaseConfiguration,
		packet: reflect.TypeOf(clientboundConfiguration.RegistryDataClientboundPacket{}),
		ids:    packetIds{protocol1_20_2: 0x05, protocol1_20_3: 0x05, protocol1_20_5: 0x07, protocol1_21: 0x07, protocol1_21_2: 0x07, protocol1_21_4: 0x07, protocol1_21_5: 0x07, protocol1_21_6: 0x07, protocol1_21_7: 0x07, protocol1_21_9: 0x07, protocol1_21_11: 0x07, protocol26_1: 0x07, protocol26_2: 0x07, protocol26_3: 0x07, protocol26_4: 0x07},
	},
	// The same tags in the one phase 1.20 and every version below it have to read them in: a
	// client before 1.20.2 has no configuration phase, and is sent them in
	// play right after the login, the way a vanilla server of that version
	// does. 1.12.2 is from before there were tags on the wire at all, and is
	// sent none: package gamedata holds no set for it to send.
	{
		phase:  types.PhasePlay,
		packet: reflect.TypeOf(clientboundConfiguration.UpdateTagsClientboundPacket{}),
		ids:    packetIds{protocol1_13: 0x55, protocol1_13_1: 0x55, protocol1_13_2: 0x55, protocol1_14: 0x5B, protocol1_14_1: 0x5B, protocol1_14_2: 0x5B, protocol1_14_3: 0x5B, protocol1_14_4: 0x5B, protocol1_15: 0x5C, protocol1_15_1: 0x5C, protocol1_15_2: 0x5C, protocol1_16: 0x5B, protocol1_16_1: 0x5B, protocol1_16_2: 0x5B, protocol1_16_3: 0x5B, protocol1_16_4: 0x5B, protocol1_17: 0x66, protocol1_17_1: 0x66, protocol1_18: 0x67, protocol1_18_2: 0x67, protocol1_19: 0x68, protocol1_19_1: 0x6B, protocol1_19_3: 0x6A, protocol1_19_4: 0x6E, protocol1_20: 0x6E},
	},
	{
		phase:  types.PhaseConfiguration,
		packet: reflect.TypeOf(clientboundConfiguration.UpdateTagsClientboundPacket{}),
		ids:    packetIds{protocol1_20_2: 0x08, protocol1_20_3: 0x09, protocol1_20_5: 0x0D, protocol1_21: 0x0D, protocol1_21_2: 0x0D, protocol1_21_4: 0x0D, protocol1_21_5: 0x0D, protocol1_21_6: 0x0D, protocol1_21_7: 0x0D, protocol1_21_9: 0x0D, protocol1_21_11: 0x0D, protocol26_1: 0x0D, protocol26_2: 0x0D, protocol26_3: 0x0E, protocol26_4: 0x0E},
	},

	// 1.20 does not spawn a player from the add entity packet: 1.20.2 is where
	// that came to be, and before it the client only spawned one from the add
	// player packet. The ids below for 1.20, 1.19.4, 1.19.3 and 1.19.1 are
	// that packet's, and the 1.20.2 step rewrites the body into its shape to
	// go under it.
	{
		phase:  types.PhasePlay,
		packet: reflect.TypeOf(clientboundPlay.AddEntityClientboundPacket{}),
		ids:    packetIds{protocol1_7_2: 0x0C, protocol1_7_6: 0x0C, protocol1_8: 0x0C, protocol1_9: 0x05, protocol1_9_1: 0x05, protocol1_9_2: 0x05, protocol1_9_3: 0x05, protocol1_10: 0x05, protocol1_11: 0x05, protocol1_11_1: 0x05, protocol1_12: 0x05, protocol1_12_1: 0x05, protocol1_12_2: 0x05, protocol1_13: 0x05, protocol1_13_1: 0x05, protocol1_13_2: 0x05, protocol1_14: 0x05, protocol1_14_1: 0x05, protocol1_14_2: 0x05, protocol1_14_3: 0x05, protocol1_14_4: 0x05, protocol1_15: 0x05, protocol1_15_1: 0x05, protocol1_15_2: 0x05, protocol1_16: 0x04, protocol1_16_1: 0x04, protocol1_16_2: 0x04, protocol1_16_3: 0x04, protocol1_16_4: 0x04, protocol1_17: 0x04, protocol1_17_1: 0x04, protocol1_18: 0x04, protocol1_18_2: 0x04, protocol1_19: 0x02, protocol1_19_1: 0x02, protocol1_19_3: 0x02, protocol1_19_4: 0x03, protocol1_20: 0x03, protocol1_20_2: 0x01, protocol1_20_3: 0x01, protocol1_20_5: 0x01, protocol1_21: 0x01, protocol1_21_2: 0x01, protocol1_21_4: 0x01, protocol1_21_5: 0x01, protocol1_21_6: 0x01, protocol1_21_7: 0x01, protocol1_21_9: 0x01, protocol1_21_11: 0x01, protocol26_1: 0x01, protocol26_2: 0x01, protocol26_3: 0x01, protocol26_4: 0x01},
	},
	// 26.2 has no swing animation: 26.3 introduced it, and before it the
	// animate packet was how an arm swing was played on an entity. The ids
	// below 26.3 are the animate's, and the 26.3 step rewrites the body into
	// its shape to go under them.
	{
		phase:  types.PhasePlay,
		packet: reflect.TypeOf(clientboundPlay.SwingAnimationClientboundPacket{}),
		ids:    packetIds{protocol1_7_2: 0x0B, protocol1_7_6: 0x0B, protocol1_8: 0x0B, protocol1_9: 0x06, protocol1_9_1: 0x06, protocol1_9_2: 0x06, protocol1_9_3: 0x06, protocol1_10: 0x06, protocol1_11: 0x06, protocol1_11_1: 0x06, protocol1_12: 0x06, protocol1_12_1: 0x06, protocol1_12_2: 0x06, protocol1_13: 0x06, protocol1_13_1: 0x06, protocol1_13_2: 0x06, protocol1_14: 0x06, protocol1_14_1: 0x06, protocol1_14_2: 0x06, protocol1_14_3: 0x06, protocol1_14_4: 0x06, protocol1_15: 0x06, protocol1_15_1: 0x06, protocol1_15_2: 0x06, protocol1_16: 0x05, protocol1_16_1: 0x05, protocol1_16_2: 0x05, protocol1_16_3: 0x05, protocol1_16_4: 0x05, protocol1_17: 0x06, protocol1_17_1: 0x06, protocol1_18: 0x06, protocol1_18_2: 0x06, protocol1_19: 0x03, protocol1_19_1: 0x03, protocol1_19_3: 0x03, protocol1_19_4: 0x04, protocol1_20: 0x04, protocol1_20_2: 0x03, protocol1_20_3: 0x03, protocol1_20_5: 0x03, protocol1_21: 0x03, protocol1_21_2: 0x03, protocol1_21_4: 0x03, protocol1_21_5: 0x02, protocol1_21_6: 0x02, protocol1_21_7: 0x02, protocol1_21_9: 0x02, protocol1_21_11: 0x02, protocol26_1: 0x02, protocol26_2: 0x02, protocol26_3: 0x7B, protocol26_4: 0x7C},
	},
	// 1.21 has no entity position sync: 1.21.2 introduced it, and before it
	// the teleport entity packet was how an entity was put where the server
	// says. The ids below for 1.21 and every version before it are the
	// teleport's, and the 1.21.2 step rewrites the body into the teleport's
	// shape to go under it.
	{
		phase:  types.PhasePlay,
		packet: reflect.TypeOf(clientboundPlay.EntityPositionSyncClientboundPacket{}),
		ids:    packetIds{protocol1_7_2: 0x18, protocol1_7_6: 0x18, protocol1_8: 0x18, protocol1_9: 0x4A, protocol1_9_1: 0x4A, protocol1_9_2: 0x4A, protocol1_9_3: 0x49, protocol1_10: 0x49, protocol1_11: 0x49, protocol1_11_1: 0x49, protocol1_12: 0x4B, protocol1_12_1: 0x4C, protocol1_12_2: 0x4C, protocol1_13: 0x50, protocol1_13_1: 0x50, protocol1_13_2: 0x50, protocol1_14: 0x56, protocol1_14_1: 0x56, protocol1_14_2: 0x56, protocol1_14_3: 0x56, protocol1_14_4: 0x56, protocol1_15: 0x57, protocol1_15_1: 0x57, protocol1_15_2: 0x57, protocol1_16: 0x56, protocol1_16_1: 0x56, protocol1_16_2: 0x56, protocol1_16_3: 0x56, protocol1_16_4: 0x56, protocol1_17: 0x61, protocol1_17_1: 0x61, protocol1_18: 0x62, protocol1_18_2: 0x62, protocol1_19: 0x63, protocol1_19_1: 0x66, protocol1_19_3: 0x64, protocol1_19_4: 0x68, protocol1_20: 0x68, protocol1_20_2: 0x6B, protocol1_20_3: 0x6D, protocol1_20_5: 0x70, protocol1_21: 0x70, protocol1_21_2: 0x20, protocol1_21_4: 0x20, protocol1_21_5: 0x1F, protocol1_21_6: 0x1F, protocol1_21_7: 0x1F, protocol1_21_9: 0x23, protocol1_21_11: 0x23, protocol26_1: 0x23, protocol26_2: 0x23, protocol26_3: 0x23, protocol26_4: 0x24},
	},
	// 1.20.2 has no event for what this server's one game event says: 1.20.3
	// is where the event that lets a joining client off its loading screen
	// appeared, and what 1.20.2 waits for instead is the default spawn
	// position packet. The ids below for 1.20.2 and every version before it
	// are that packet's, and the 1.20.3 step rewrites the body into its shape
	// to go under it.
	{
		phase:  types.PhasePlay,
		packet: reflect.TypeOf(clientboundPlay.GameEventClientboundPacket{}),
		ids:    packetIds{protocol1_7_2: 0x05, protocol1_7_6: 0x05, protocol1_8: 0x05, protocol1_9: 0x43, protocol1_9_1: 0x43, protocol1_9_2: 0x43, protocol1_9_3: 0x43, protocol1_10: 0x43, protocol1_11: 0x43, protocol1_11_1: 0x43, protocol1_12: 0x45, protocol1_12_1: 0x46, protocol1_12_2: 0x46, protocol1_13: 0x49, protocol1_13_1: 0x49, protocol1_13_2: 0x49, protocol1_14: 0x4D, protocol1_14_1: 0x4D, protocol1_14_2: 0x4D, protocol1_14_3: 0x4D, protocol1_14_4: 0x4D, protocol1_15: 0x4E, protocol1_15_1: 0x4E, protocol1_15_2: 0x4E, protocol1_16: 0x42, protocol1_16_1: 0x42, protocol1_16_2: 0x42, protocol1_16_3: 0x42, protocol1_16_4: 0x42, protocol1_17: 0x4B, protocol1_17_1: 0x4B, protocol1_18: 0x4B, protocol1_18_2: 0x4B, protocol1_19: 0x4A, protocol1_19_1: 0x4D, protocol1_19_3: 0x4C, protocol1_19_4: 0x50, protocol1_20: 0x50, protocol1_20_2: 0x52, protocol1_20_3: 0x20, protocol1_20_5: 0x22, protocol1_21: 0x22, protocol1_21_2: 0x23, protocol1_21_4: 0x23, protocol1_21_5: 0x22, protocol1_21_6: 0x22, protocol1_21_7: 0x22, protocol1_21_9: 0x26, protocol1_21_11: 0x26, protocol26_1: 0x26, protocol26_2: 0x26, protocol26_3: 0x27, protocol26_4: 0x28},
	},
	{
		phase:  types.PhasePlay,
		packet: reflect.TypeOf(clientboundCommon.KeepAliveClientboundPacket{}),
		ids:    packetIds{protocol1_7_2: 0x00, protocol1_7_6: 0x00, protocol1_8: 0x00, protocol1_9: 0x1F, protocol1_9_1: 0x1F, protocol1_9_2: 0x1F, protocol1_9_3: 0x1F, protocol1_10: 0x1F, protocol1_11: 0x1F, protocol1_11_1: 0x1F, protocol1_12: 0x1F, protocol1_12_1: 0x1F, protocol1_12_2: 0x1F, protocol1_13: 0x21, protocol1_13_1: 0x21, protocol1_13_2: 0x21, protocol1_14: 0x20, protocol1_14_1: 0x20, protocol1_14_2: 0x20, protocol1_14_3: 0x20, protocol1_14_4: 0x20, protocol1_15: 0x21, protocol1_15_1: 0x21, protocol1_15_2: 0x21, protocol1_16: 0x20, protocol1_16_1: 0x20, protocol1_16_2: 0x1F, protocol1_16_3: 0x1F, protocol1_16_4: 0x1F, protocol1_17: 0x21, protocol1_17_1: 0x21, protocol1_18: 0x21, protocol1_18_2: 0x21, protocol1_19: 0x1E, protocol1_19_1: 0x20, protocol1_19_3: 0x1F, protocol1_19_4: 0x23, protocol1_20: 0x23, protocol1_20_2: 0x24, protocol1_20_3: 0x24, protocol1_20_5: 0x26, protocol1_21: 0x26, protocol1_21_2: 0x27, protocol1_21_4: 0x27, protocol1_21_5: 0x26, protocol1_21_6: 0x26, protocol1_21_7: 0x26, protocol1_21_9: 0x2B, protocol1_21_11: 0x2B, protocol26_1: 0x2C, protocol26_2: 0x2C, protocol26_3: 0x2D, protocol26_4: 0x2E},
	},
	// The chunk packet's shape is identical from 1.21.5 to 26.2, so no
	// transformer carries it between those versions, even though a body for
	// one is wrong for another: sections name block states by each version's
	// own numbering, and package world resolves that before the packet exists
	// by building a packet per version. Outside that range the packet's own
	// fields are carried by the steps that changed them -- the light masks at
	// 26.3, the heightmaps at 1.21.5 and 1.20.2, the trust edges flag at 1.20
	// -- and at 1.18 the packet
	// whole, since 1.17.1 reads it under this id as the chunk alone, its
	// light in the packet below.
	{
		phase:  types.PhasePlay,
		packet: reflect.TypeOf(clientboundPlay.LevelChunkWithLightClientboundPacket{}),
		ids:    packetIds{protocol1_14: 0x21, protocol1_14_1: 0x21, protocol1_14_2: 0x21, protocol1_14_3: 0x21, protocol1_14_4: 0x21, protocol1_15: 0x22, protocol1_15_1: 0x22, protocol1_15_2: 0x22, protocol1_16: 0x21, protocol1_16_1: 0x21, protocol1_16_2: 0x20, protocol1_16_3: 0x20, protocol1_16_4: 0x20, protocol1_17: 0x22, protocol1_17_1: 0x22, protocol1_18: 0x22, protocol1_18_2: 0x22, protocol1_19: 0x1F, protocol1_19_1: 0x21, protocol1_19_3: 0x20, protocol1_19_4: 0x24, protocol1_20: 0x24, protocol1_20_2: 0x25, protocol1_20_3: 0x25, protocol1_20_5: 0x27, protocol1_21: 0x27, protocol1_21_2: 0x28, protocol1_21_4: 0x28, protocol1_21_5: 0x27, protocol1_21_6: 0x27, protocol1_21_7: 0x27, protocol1_21_9: 0x2C, protocol1_21_11: 0x2C, protocol26_1: 0x2D, protocol26_2: 0x2D, protocol26_3: 0x2E, protocol26_4: 0x2F},
	},
	// 1.17.1 reads a chunk's light in a packet of its own, sent ahead of the
	// chunk: 1.18 is where the light joined the chunk packet, and every
	// version from it on has no id for this one. Package world builds one
	// beside each chunk for a version that reads it, and the 1.17 step
	// rewrites it for 1.16.4, which reads its masks as plain numbers. 1.13.2
	// has no id for it or for the chunk packet above, since it reads the two
	// as one: see the packet below.
	{
		phase:  types.PhasePlay,
		packet: reflect.TypeOf(clientboundPlay.LightUpdateClientboundPacket{}),
		ids:    packetIds{protocol1_14: 0x24, protocol1_14_1: 0x24, protocol1_14_2: 0x24, protocol1_14_3: 0x24, protocol1_14_4: 0x24, protocol1_15: 0x25, protocol1_15_1: 0x25, protocol1_15_2: 0x25, protocol1_16: 0x24, protocol1_16_1: 0x24, protocol1_16_2: 0x23, protocol1_16_3: 0x23, protocol1_16_4: 0x23, protocol1_17: 0x25, protocol1_17_1: 0x25},
	},
	// 1.13.2 reads a chunk's light inside the chunk packet, behind each
	// section's blocks, where the versions above read the chunk alone, and
	// so do 1.13.1, 1.13 and 1.12.2.
	// Package world builds this for it in place of the two packets above, and
	// the steps between carry its halves as they carry those two, until the
	// 1.14 step makes them one.
	{
		phase:  types.PhasePlay,
		packet: reflect.TypeOf(clientboundPlay.LevelChunkWithSectionLightClientboundPacket{}),
		ids:    packetIds{protocol1_7_2: 0x26, protocol1_7_6: 0x26, protocol1_8: 0x26, protocol1_9: 0x20, protocol1_9_1: 0x20, protocol1_9_2: 0x20, protocol1_9_3: 0x20, protocol1_10: 0x20, protocol1_11: 0x20, protocol1_11_1: 0x20, protocol1_12: 0x20, protocol1_12_1: 0x20, protocol1_12_2: 0x20, protocol1_13: 0x22, protocol1_13_1: 0x22, protocol1_13_2: 0x22},
	},
	{
		phase:  types.PhasePlay,
		packet: reflect.TypeOf(clientboundPlay.LoginClientboundPacket{}),
		ids:    packetIds{protocol1_7_2: 0x01, protocol1_7_6: 0x01, protocol1_8: 0x01, protocol1_9: 0x23, protocol1_9_1: 0x23, protocol1_9_2: 0x23, protocol1_9_3: 0x23, protocol1_10: 0x23, protocol1_11: 0x23, protocol1_11_1: 0x23, protocol1_12: 0x23, protocol1_12_1: 0x23, protocol1_12_2: 0x23, protocol1_13: 0x25, protocol1_13_1: 0x25, protocol1_13_2: 0x25, protocol1_14: 0x25, protocol1_14_1: 0x25, protocol1_14_2: 0x25, protocol1_14_3: 0x25, protocol1_14_4: 0x25, protocol1_15: 0x26, protocol1_15_1: 0x26, protocol1_15_2: 0x26, protocol1_16: 0x25, protocol1_16_1: 0x25, protocol1_16_2: 0x24, protocol1_16_3: 0x24, protocol1_16_4: 0x24, protocol1_17: 0x26, protocol1_17_1: 0x26, protocol1_18: 0x26, protocol1_18_2: 0x26, protocol1_19: 0x23, protocol1_19_1: 0x25, protocol1_19_3: 0x24, protocol1_19_4: 0x28, protocol1_20: 0x28, protocol1_20_2: 0x29, protocol1_20_3: 0x29, protocol1_20_5: 0x2B, protocol1_21: 0x2B, protocol1_21_2: 0x2C, protocol1_21_4: 0x2C, protocol1_21_5: 0x2B, protocol1_21_6: 0x2B, protocol1_21_7: 0x2B, protocol1_21_9: 0x30, protocol1_21_11: 0x30, protocol26_1: 0x31, protocol26_2: 0x31, protocol26_3: 0x32, protocol26_4: 0x33},
	},
	{
		phase:  types.PhasePlay,
		packet: reflect.TypeOf(clientboundPlay.PlayerInfoRemoveClientboundPacket{}),
		ids:    packetIds{protocol1_7_2: 0x38, protocol1_7_6: 0x38, protocol1_8: 0x38, protocol1_9: 0x2D, protocol1_9_1: 0x2D, protocol1_9_2: 0x2D, protocol1_9_3: 0x2D, protocol1_10: 0x2D, protocol1_11: 0x2D, protocol1_11_1: 0x2D, protocol1_12: 0x2D, protocol1_12_1: 0x2E, protocol1_12_2: 0x2E, protocol1_13: 0x30, protocol1_13_1: 0x30, protocol1_13_2: 0x30, protocol1_14: 0x33, protocol1_14_1: 0x33, protocol1_14_2: 0x33, protocol1_14_3: 0x33, protocol1_14_4: 0x33, protocol1_15: 0x34, protocol1_15_1: 0x34, protocol1_15_2: 0x34, protocol1_16: 0x33, protocol1_16_1: 0x33, protocol1_16_2: 0x32, protocol1_16_3: 0x32, protocol1_16_4: 0x32, protocol1_17: 0x36, protocol1_17_1: 0x36, protocol1_18: 0x36, protocol1_18_2: 0x36, protocol1_19: 0x34, protocol1_19_1: 0x37, protocol1_19_3: 0x35, protocol1_19_4: 0x39, protocol1_20: 0x39, protocol1_20_2: 0x3B, protocol1_20_3: 0x3B, protocol1_20_5: 0x3D, protocol1_21: 0x3D, protocol1_21_2: 0x3F, protocol1_21_4: 0x3F, protocol1_21_5: 0x3E, protocol1_21_6: 0x3E, protocol1_21_7: 0x3E, protocol1_21_9: 0x43, protocol1_21_11: 0x43, protocol26_1: 0x45, protocol26_2: 0x45, protocol26_3: 0x46, protocol26_4: 0x47},
	},
	{
		phase:  types.PhasePlay,
		packet: reflect.TypeOf(clientboundPlay.PlayerInfoUpdateClientboundPacket{}),
		ids:    packetIds{protocol1_7_2: 0x38, protocol1_7_6: 0x38, protocol1_8: 0x38, protocol1_9: 0x2D, protocol1_9_1: 0x2D, protocol1_9_2: 0x2D, protocol1_9_3: 0x2D, protocol1_10: 0x2D, protocol1_11: 0x2D, protocol1_11_1: 0x2D, protocol1_12: 0x2D, protocol1_12_1: 0x2E, protocol1_12_2: 0x2E, protocol1_13: 0x30, protocol1_13_1: 0x30, protocol1_13_2: 0x30, protocol1_14: 0x33, protocol1_14_1: 0x33, protocol1_14_2: 0x33, protocol1_14_3: 0x33, protocol1_14_4: 0x33, protocol1_15: 0x34, protocol1_15_1: 0x34, protocol1_15_2: 0x34, protocol1_16: 0x33, protocol1_16_1: 0x33, protocol1_16_2: 0x32, protocol1_16_3: 0x32, protocol1_16_4: 0x32, protocol1_17: 0x36, protocol1_17_1: 0x36, protocol1_18: 0x36, protocol1_18_2: 0x36, protocol1_19: 0x34, protocol1_19_1: 0x37, protocol1_19_3: 0x36, protocol1_19_4: 0x3A, protocol1_20: 0x3A, protocol1_20_2: 0x3C, protocol1_20_3: 0x3C, protocol1_20_5: 0x3E, protocol1_21: 0x3E, protocol1_21_2: 0x40, protocol1_21_4: 0x40, protocol1_21_5: 0x3F, protocol1_21_6: 0x3F, protocol1_21_7: 0x3F, protocol1_21_9: 0x44, protocol1_21_11: 0x44, protocol26_1: 0x46, protocol26_2: 0x46, protocol26_3: 0x47, protocol26_4: 0x48},
	},
	{
		phase:  types.PhasePlay,
		packet: reflect.TypeOf(clientboundPlay.PlayerPositionClientboundPacket{}),
		ids:    packetIds{protocol1_7_2: 0x08, protocol1_7_6: 0x08, protocol1_8: 0x08, protocol1_9: 0x2E, protocol1_9_1: 0x2E, protocol1_9_2: 0x2E, protocol1_9_3: 0x2E, protocol1_10: 0x2E, protocol1_11: 0x2E, protocol1_11_1: 0x2E, protocol1_12: 0x2E, protocol1_12_1: 0x2F, protocol1_12_2: 0x2F, protocol1_13: 0x32, protocol1_13_1: 0x32, protocol1_13_2: 0x32, protocol1_14: 0x35, protocol1_14_1: 0x35, protocol1_14_2: 0x35, protocol1_14_3: 0x35, protocol1_14_4: 0x35, protocol1_15: 0x36, protocol1_15_1: 0x36, protocol1_15_2: 0x36, protocol1_16: 0x35, protocol1_16_1: 0x35, protocol1_16_2: 0x34, protocol1_16_3: 0x34, protocol1_16_4: 0x34, protocol1_17: 0x38, protocol1_17_1: 0x38, protocol1_18: 0x38, protocol1_18_2: 0x38, protocol1_19: 0x36, protocol1_19_1: 0x39, protocol1_19_3: 0x38, protocol1_19_4: 0x3C, protocol1_20: 0x3C, protocol1_20_2: 0x3E, protocol1_20_3: 0x3E, protocol1_20_5: 0x40, protocol1_21: 0x40, protocol1_21_2: 0x42, protocol1_21_4: 0x42, protocol1_21_5: 0x41, protocol1_21_6: 0x41, protocol1_21_7: 0x41, protocol1_21_9: 0x46, protocol1_21_11: 0x46, protocol26_1: 0x48, protocol26_2: 0x48, protocol26_3: 0x49, protocol26_4: 0x4A},
	},
	{
		phase:  types.PhasePlay,
		packet: reflect.TypeOf(clientboundPlay.RemoveEntitiesClientboundPacket{}),
		ids:    packetIds{protocol1_7_2: 0x13, protocol1_7_6: 0x13, protocol1_8: 0x13, protocol1_9: 0x30, protocol1_9_1: 0x30, protocol1_9_2: 0x30, protocol1_9_3: 0x30, protocol1_10: 0x30, protocol1_11: 0x30, protocol1_11_1: 0x30, protocol1_12: 0x31, protocol1_12_1: 0x32, protocol1_12_2: 0x32, protocol1_13: 0x35, protocol1_13_1: 0x35, protocol1_13_2: 0x35, protocol1_14: 0x37, protocol1_14_1: 0x37, protocol1_14_2: 0x37, protocol1_14_3: 0x37, protocol1_14_4: 0x37, protocol1_15: 0x38, protocol1_15_1: 0x38, protocol1_15_2: 0x38, protocol1_16: 0x37, protocol1_16_1: 0x37, protocol1_16_2: 0x36, protocol1_16_3: 0x36, protocol1_16_4: 0x36, protocol1_17: 0x3A, protocol1_17_1: 0x3A, protocol1_18: 0x3A, protocol1_18_2: 0x3A, protocol1_19: 0x38, protocol1_19_1: 0x3B, protocol1_19_3: 0x3A, protocol1_19_4: 0x3E, protocol1_20: 0x3E, protocol1_20_2: 0x40, protocol1_20_3: 0x40, protocol1_20_5: 0x42, protocol1_21: 0x42, protocol1_21_2: 0x47, protocol1_21_4: 0x47, protocol1_21_5: 0x46, protocol1_21_6: 0x46, protocol1_21_7: 0x46, protocol1_21_9: 0x4B, protocol1_21_11: 0x4B, protocol26_1: 0x4D, protocol26_2: 0x4D, protocol26_3: 0x4E, protocol26_4: 0x4F},
	},
	{
		phase:  types.PhasePlay,
		packet: reflect.TypeOf(clientboundPlay.RotateHeadClientboundPacket{}),
		ids:    packetIds{protocol1_7_2: 0x19, protocol1_7_6: 0x19, protocol1_8: 0x19, protocol1_9: 0x34, protocol1_9_1: 0x34, protocol1_9_2: 0x34, protocol1_9_3: 0x34, protocol1_10: 0x34, protocol1_11: 0x34, protocol1_11_1: 0x34, protocol1_12: 0x35, protocol1_12_1: 0x36, protocol1_12_2: 0x36, protocol1_13: 0x39, protocol1_13_1: 0x39, protocol1_13_2: 0x39, protocol1_14: 0x3B, protocol1_14_1: 0x3B, protocol1_14_2: 0x3B, protocol1_14_3: 0x3B, protocol1_14_4: 0x3B, protocol1_15: 0x3C, protocol1_15_1: 0x3C, protocol1_15_2: 0x3C, protocol1_16: 0x3B, protocol1_16_1: 0x3B, protocol1_16_2: 0x3A, protocol1_16_3: 0x3A, protocol1_16_4: 0x3A, protocol1_17: 0x3E, protocol1_17_1: 0x3E, protocol1_18: 0x3E, protocol1_18_2: 0x3E, protocol1_19: 0x3C, protocol1_19_1: 0x3F, protocol1_19_3: 0x3E, protocol1_19_4: 0x42, protocol1_20: 0x42, protocol1_20_2: 0x44, protocol1_20_3: 0x46, protocol1_20_5: 0x48, protocol1_21: 0x48, protocol1_21_2: 0x4D, protocol1_21_4: 0x4D, protocol1_21_5: 0x4C, protocol1_21_6: 0x4C, protocol1_21_7: 0x4C, protocol1_21_9: 0x51, protocol1_21_11: 0x51, protocol26_1: 0x53, protocol26_2: 0x53, protocol26_3: 0x55, protocol26_4: 0x56},
	},
	// 1.13.2 has no chunk cache centre: 1.14 is where the server came to say
	// which chunk a client's view is centred on, and before it the client
	// centres its view on where it stands. Package world leaves the packet
	// out of what it sends such a client.
	{
		phase:  types.PhasePlay,
		packet: reflect.TypeOf(clientboundPlay.SetChunkCacheCenterClientboundPacket{}),
		ids:    packetIds{protocol1_14: 0x40, protocol1_14_1: 0x40, protocol1_14_2: 0x40, protocol1_14_3: 0x40, protocol1_14_4: 0x40, protocol1_15: 0x41, protocol1_15_1: 0x41, protocol1_15_2: 0x41, protocol1_16: 0x40, protocol1_16_1: 0x40, protocol1_16_2: 0x40, protocol1_16_3: 0x40, protocol1_16_4: 0x40, protocol1_17: 0x49, protocol1_17_1: 0x49, protocol1_18: 0x49, protocol1_18_2: 0x49, protocol1_19: 0x48, protocol1_19_1: 0x4B, protocol1_19_3: 0x4A, protocol1_19_4: 0x4E, protocol1_20: 0x4E, protocol1_20_2: 0x50, protocol1_20_3: 0x52, protocol1_20_5: 0x54, protocol1_21: 0x54, protocol1_21_2: 0x58, protocol1_21_4: 0x58, protocol1_21_5: 0x57, protocol1_21_6: 0x57, protocol1_21_7: 0x57, protocol1_21_9: 0x5C, protocol1_21_11: 0x5C, protocol26_1: 0x5E, protocol26_2: 0x5E, protocol26_3: 0x60, protocol26_4: 0x61},
	},
	{
		phase:  types.PhasePlay,
		packet: reflect.TypeOf(clientboundPlay.SetEntityDataClientboundPacket{}),
		ids:    packetIds{protocol1_7_2: 0x1C, protocol1_7_6: 0x1C, protocol1_8: 0x1C, protocol1_9: 0x39, protocol1_9_1: 0x39, protocol1_9_2: 0x39, protocol1_9_3: 0x39, protocol1_10: 0x39, protocol1_11: 0x39, protocol1_11_1: 0x39, protocol1_12: 0x3B, protocol1_12_1: 0x3C, protocol1_12_2: 0x3C, protocol1_13: 0x3F, protocol1_13_1: 0x3F, protocol1_13_2: 0x3F, protocol1_14: 0x43, protocol1_14_1: 0x43, protocol1_14_2: 0x43, protocol1_14_3: 0x43, protocol1_14_4: 0x43, protocol1_15: 0x44, protocol1_15_1: 0x44, protocol1_15_2: 0x44, protocol1_16: 0x44, protocol1_16_1: 0x44, protocol1_16_2: 0x44, protocol1_16_3: 0x44, protocol1_16_4: 0x44, protocol1_17: 0x4D, protocol1_17_1: 0x4D, protocol1_18: 0x4D, protocol1_18_2: 0x4D, protocol1_19: 0x4D, protocol1_19_1: 0x50, protocol1_19_3: 0x4E, protocol1_19_4: 0x52, protocol1_20: 0x52, protocol1_20_2: 0x54, protocol1_20_3: 0x56, protocol1_20_5: 0x58, protocol1_21: 0x58, protocol1_21_2: 0x5D, protocol1_21_4: 0x5D, protocol1_21_5: 0x5C, protocol1_21_6: 0x5C, protocol1_21_7: 0x5C, protocol1_21_9: 0x61, protocol1_21_11: 0x61, protocol26_1: 0x63, protocol26_2: 0x63, protocol26_3: 0x65, protocol26_4: 0x66},
	},
}

// registerSectionLightTransformers carries the chunk with section light --
// the chunk packet and the light update, one behind the other -- down the
// chain as the two packets it is made of: at every step above 1.14, each
// half by whatever carries its own packet there, so the two arrive at 1.14
// in the shapes 1.14 sends them in, and at the 1.14 step into the one chunk
// 1.13.2 reads -- which the 1.13 step carries on down to 1.12.2's. It runs
// after every other downgrade is registered, since the halves are carried by
// those.
func registerSectionLightTransformers(packetRegistry *Registry) {
	chunk := reflect.TypeOf(clientboundPlay.LevelChunkWithLightClientboundPacket{})
	light := reflect.TypeOf(clientboundPlay.LightUpdateClientboundPacket{})
	paired := reflect.TypeOf(clientboundPlay.LevelChunkWithSectionLightClientboundPacket{})

	for _, version := range types.SupportedProtocolVersions {
		if version.ID <= types.ProtocolVersions.MINECRAFT_1_14.ID {
			continue
		}

		chunkTransformer := packetRegistry.downgrades[transformKey{Phase: types.PhasePlay, PacketType: chunk, ProtocolID: version.ID}]
		lightTransformer := packetRegistry.downgrades[transformKey{Phase: types.PhasePlay, PacketType: light, ProtocolID: version.ID}]

		if chunkTransformer == nil && lightTransformer == nil {
			continue
		}

		packetRegistry.RegisterDowngrade(types.PhasePlay, version, paired, transformers.Paired(chunkTransformer, lightTransformer))
	}

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_14,
		paired,
		transformers.DowngradeLevelChunkWithSectionLightTo1_13_2,
	)

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_13,
		paired,
		transformers.DowngradeLevelChunkWithSectionLightTo1_12_2,
	)

	// 1.9.3 gave the chunk its list of block entities; 1.9.2 reads a chunk
	// that ends at its sections, and 1.9.1 and 1.9 the same chunk under the
	// same id.
	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_9_3,
		paired,
		transformers.DowngradeLevelChunkWithSectionLightTo1_9_2,
	)

	// 1.9 built the chunk around a palette; 1.8 reads a section's blocks as
	// shorts, every section's light behind all of them, and a chunk that
	// has come into view as a map chunk bulk.
	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_9,
		paired,
		transformers.DowngradeLevelChunkWithSectionLightTo1_8,
	)

	// 1.8 reads the bulk's bytes as they are, a short to a block; 1.7.6
	// reads them deflated, a byte to a block and the variants behind, and
	// counts the bulk's chunks in a short in front of them all.
	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_8,
		paired,
		transformers.DowngradeLevelChunkWithSectionLightTo1_7_6,
	)
}

// A RegistryCodecSource hands out the registries a client before 1.20.2 reads
// out of its play login, encoded as the one compound that login carries.
//
// It is asked for here, of all places, because that compound is the one thing
// a transformer has to write that the body it is given does not carry: the
// login packet is encoded at the latest version, which sends the registries
// in the configuration phase and puts nothing of them in the login, so the
// 1.20.2 step's login transformer is built around the compound rather than
// reading it from anywhere. Package gamedata is the source there is; nil
// builds a registry that refuses every 1.20 login rather than sending one
// without its registries.
type RegistryCodecSource interface {
	RegistryCodecFor(version types.ProtocolVersion) []byte

	// DimensionTypeFor is the dimension type a version's play login spells
	// out, for the one version below 1.19 that reads it there rather than
	// as a name: see the 1.19 step's login transformer. For a version below
	// 1.16.2 it is the name that login holds instead, as the string it is
	// written as: see the 1.16.2 step's.
	DimensionTypeFor(version types.ProtocolVersion) []byte
}

// NewDefaultRegistry builds the registry every connection resolves its packets
// through: every packet this server speaks, the id each version gives it, and
// the transformers that carry bodies between neighbouring versions, one of
// which carries the registries registryCodecs hands out.
func NewDefaultRegistry(registryCodecs RegistryCodecSource) *Registry {
	registry := NewRegistry()
	registerPackets(registry, registryCodecs)

	return registry
}

func registerPackets(packetRegistry *Registry, registryCodecs RegistryCodecSource) {
	for _, entry := range serverboundPackets {
		packetRegistry.RegisterServerbound(entry.phase, entry.packet, entry.decoder, entry.handler)

		for protocolId, packetId := range entry.ids {
			packetRegistry.RegisterServerboundId(entry.phase, types.GetProtocolVersionById(protocolId), entry.packet, packetId)
		}
	}

	for _, entry := range clientboundPackets {
		for protocolId, packetId := range entry.ids {
			packetRegistry.RegisterClientboundId(entry.phase, types.GetProtocolVersionById(protocolId), entry.packet, packetId)
		}
	}

	registerTransformers(packetRegistry, registryCodecs)
}

// registerTransformers records every packet whose body differs between two
// neighbouring versions, and how to carry it across.
//
// A transformer is registered against the version its input is at: an upgrade
// from the version the client sent, and a downgrade from the version the server
// encoded at. A packet with nothing registered for a step crosses it untouched,
// which is what all but the few below do.
//
// The counts below leave out the chunk with section light 1.13.2 is sent,
// which every step that carries the chunk packet or the light packet carries
// as well, by the same transformers: see registerSectionLightTransformers.
//
// The 26.4 step carries four, all downwards. The login success, from whose
// end 26.4's byte of options comes off; the play login, whose spawn info
// 26.4 took the hashed seed and the debug flag out of, which go back in as
// zero and as false; the add entity packet, for the registry renumbering
// again, since 26.4's frostbite and ice ball sort before the player; and
// the entity position sync, into which 26.4 put the head's yaw, which comes
// off. Nothing a client sends changed shape, so nothing goes upwards. What
// 26.4 changed most is no transformer's to carry: the login is encrypted by
// a key exchange where every version before sends a secret under an RSA
// key, the cipher goes on after an acknowledgement of its own, and
// compression starts with the login success rather than with the packet
// that announces it. Those are different exchanges rather than one
// exchange laid out differently, so each has packets of its own in the
// tables above, and the handlers ask the version which one a login is: see
// ProtocolVersion.ExchangesSessionKeys and DefersCompression. Every other
// packet this server speaks is wire-identical in 777 and 778, checked
// against the two clients' own classes: the chunk and light packets, the
// registry and tag payloads, the player list and the entity metadata
// included, and the dimension type and biome codecs ask for the same
// fields. The rest of the bump is data: two synchronized registries more,
// a sixteenth tag set, 26.4's own content in the registries the two share,
// and twenty-five blocks.
//
// The 26.3 step carries eight, six downwards and two upwards, because 26.3 is
// where the arm swing was reworked on both sides and where a bit set changed
// shape on the wire. Downwards: the chunk packet and the light packet 1.17.1
// reads, whose four light masks are bit sets, sent as counted bytes from 26.3
// on and read as counted longs before it; the play login,
// whose spawn info spells the previous game mode as an optional var int
// where 26.2 reads a byte that is -1 for none; the add entity packet, for
// the registry renumbering again, since 26.3's cushion and poplar boats
// sort before the player; the entity position sync, whose point and delta
// movement 26.3 turned into a path, so the path type comes off and the
// delta goes back in as zero; and the swing animation, a packet 26.3 added
// that 26.2 reads as the animate packet, the entity and a byte naming the
// arm. Upwards: the punch, which 26.2 sends as the swing with a hand 26.3
// does without, and the accept teleportation, onto which 26.3 put the
// position and the rotation, which go in as zero since nothing here reads
// them. Every other packet this server speaks is wire-identical in 776 and
// 777, checked against the two clients' own classes: the chunk packet but
// for its masks, the registry and tag payloads and the entity metadata
// included, and the dimension type and biome codecs ask for the same fields. The rest of the
// bump is data: three synchronized registries more, 26.3's own content in
// the ones it shares, and the block state table from its jar.
//
// The 26.2 step carries three packets. Two are 26.2 adding a field to the end
// of something -- the login success and the play login -- and the third is the
// add entity packet, whose entity type field 26.2's registry additions
// renumbered. Every other packet this server speaks is identical in the two,
// which is checked against the client's own classes rather than assumed.
//
// The 1.21.11 step carries only the add entity packet, for the registry
// renumbering again: 26.1 numbers entity types as 1.21.11 does, and 1.21.9
// does not. Of everything else this server speaks, the only shape 26.1
// changed is inside the chunk packet's section data -- 26.1 added a fluid
// count to each section -- and chunk packets never cross versions, because
// package world builds one per version before anything is sent. The rest of
// 774's bump is all data -- the reworked dimension type and biome schema, and
// two new synchronized registries -- which is package gamedata's job.
//
// The 1.21.9 step carries two. The add entity packet changed shape there --
// 1.21.9 turned the three velocity shorts at the end into a quantized vector
// in the middle -- on top of the registry renumbering. And the set entity
// data packet names the pose serializer by its spot in a registry 1.21.9
// removed an entry from, so the number moves back up on the way down.
//
// The 1.21.7 step registers nothing, checked the same way: every packet this
// server speaks is wire-identical in 772 and 773, entity packets included. It
// does renumber packet ids, though -- the clientbound play packets 773 added
// shifted seven ids this server sends -- and the rest of the bump is data
// again, all of it from 1.21.7's own jar.
//
// The 1.21.6 step carries the add entity packet once more, for the registry
// renumbering alone: 1.21.6 added the happy ghast, which sorts before the
// player. Every other packet this server speaks is wire-identical in 770 and
// 771 -- 1.21.6's dialogs and waypoints are new packets appended after
// everything this server sends, so not even the clientbound ids moved -- and
// the rest of the bump is data: one synchronized registry fewer, and the
// block state table from 1.21.5's own jar.
//
// The 1.21.5 step carries two. The add entity packet, for the registry
// renumbering yet again: 1.21.5 split the potion entity in two, and both
// halves sort before the player. And the chunk packet, for the first time:
// 1.21.5 turned its heightmaps from an NBT compound into a counted map,
// which is a change to the packet's own shape rather than to the sections
// inside it, so it is a transformer's job. The other thing 1.21.5 changed
// about a chunk -- the length prefix a 1.21.4 paletted container carries
// before its data -- is inside the sections, and package world settles it
// per version as it does every other difference in there. Everything else
// this server speaks is wire-identical in 769 and 770, checked the same way,
// and the rest of the bump is data: eight synchronized registries fewer, and
// the block state table from 1.21.4's own jar.
//
// The 1.21.4 step carries two. The add entity packet, for the registry
// renumbering once more, in the other direction for once: 1.21.4 retired the
// transient creaking, which sat before the player, so the number goes up on
// the way down. And the player info update packet, whose hat action 1.21.4
// added: 1.21.2 has no bit for it and no field, so both come off. Everything
// else this server speaks is wire-identical in 768 and 769, chunk packet
// included, and the rest of the bump is data: the same twelve registries
// with 1.21.2's own content, and the block state table from its jar.
//
// The 1.21.2 step carries seven, more than every other step together, because
// 1.21.2 is where movement was reworked. Downwards: the add entity packet, for
// the registry renumbering at its widest; the login success, which 1.21 ends
// with a flag 1.21.2 removed; the play login, whose spawn info gained the sea
// level; the player info update, whose list order action 1.21.2 added; the
// player position packet, which 1.21.2 rebuilt around a delta movement; and
// the entity position sync, which 1.21 has no packet for and reads as a
// teleport. Upwards: the player input, which 1.21 reports as two floats and a
// flag byte where 1.21.2 reads a byte of bits. The chunk packet, the registry
// and tag payloads and the entity metadata are wire-identical in 767 and 768,
// checked the same way, and the rest of the bump is data: one synchronized
// registry fewer, and the block state table from 1.21.1's jar.
//
// The 1.21 step registers nothing, checked the same way as the 1.21.7 step:
// every packet this server speaks is wire-identical in 766 and 767, the
// chunk packet and the entity metadata included, and the entity type registry
// numbers the player alike in both, as does the block state table. 1.21's
// additions all sit behind what this server sends. The rest of the bump is
// data: three synchronized registries fewer, and 1.20.6's own content in the
// ones it keeps.
//
// The 1.20.5 step carries five, all downwards, because 1.20.5 is where the
// login was reworked on both sides of the configuration phase. The
// encryption request, whose should authenticate flag 1.20.5 appended; the
// login success, whose strict error handling flag 1.20.5 is where it first
// appeared; the play login, whose dimension type 1.20.5 turned from a name
// into a registry index and whose enforces secure chat flag it moved in from
// the server data packet; the add entity packet, for the registry renumbering
// at the bottom of the chain; and the entity metadata, whose pose serializer
// 1.20.5's particles serializer pushed up one. The one change this step has
// that no transformer can make is the registry data itself: 1.20.3 reads
// every registry in one packet, as one compound, where 1.20.5 reads one
// packet per registry, so package gamedata encodes that version's set in
// the older shape rather than rewriting a packet into several. Everything
// else this server speaks is wire-identical in 765 and 766, the chunk packet
// and the tags included, and the rest of the bump is data: two synchronized
// registries fewer, 1.20.4's own content in the ones it keeps, and the block
// state table from its jar.
//
// The 1.20.3 step carries two, both downwards. The add entity packet, for
// the registry renumbering once more: 1.20.3 added the breeze and its wind
// charge, both before the player. And the game event, which 1.20.2 has no
// event for: 1.20.3 is where the event that lets a joining client off its
// loading screen appeared, and 1.20.2 reads the default spawn position
// packet as that, so the id table names that packet for it and the step
// rewrites the body into its shape. Everything else this server speaks is
// wire-identical in 764 and 765, checked the same way as the 1.20.5 step --
// 1.20.3 turned text components from JSON into NBT, but the only component
// this server sends is the login disconnect's, which stayed JSON -- and the
// rest of the bump is data: the same six registries with 1.20.2's own tags,
// and the block state table from its jar.
//
// The 1.20.2 step carries four, because 1.20.2 is where the configuration
// phase appeared and with it everything a 1.20 client does without.
// Downwards: the play login, which 1.20 lays out in its own order and reads
// the registries out of, as the one compound the configuration phase went on
// to carry in a packet -- which is why the transformer is built around what
// registryCodecs hands out, the one body rewrite that needs something the
// body does not carry; the add entity packet, which 1.20 has no way to spawn
// a player from and reads as the add player packet instead; and the chunk
// packet, whose heightmap compound 1.20 reads with a root name, since 1.20.2
// is where network NBT lost its name. Upwards: the login start, whose uuid
// 1.20 sends as an optional. Everything else this server speaks is
// wire-identical in 763 and 764, checked the same way -- the entity
// metadata's serializers are registered in the same order, and the tags,
// which 1.20 reads as a play packet, are the same body -- and the rest of
// the bump is data: the same six registries with 1.20's own content, and
// the block state table from its jar.
//
// The 1.20 step carries two, both downwards, for the two packets 1.20 laid
// out differently from 1.19.4: the play login, to whose end 1.20 appended
// the portal cooldown and whose registries are 1.19.4's own -- so this
// rewrite is built around what registryCodecs hands out for 1.19.4, the
// way the 1.20.2 step's is around 1.20's -- and the chunk packet, whose
// light data 1.19.4 opens with the trust edges flag 1.20 took off. Every
// packet this server speaks is numbered alike in 762 and 763, in every
// phase, and everything else is wire-identical, checked the same way; the
// rest of the bump is data: the same six registries, two of them empty
// because 1.19.4 keeps the armor trims behind a feature flag, with 1.19.4's
// own content, and the block state table from its jar.
//
// The 1.19.4 step carries three, all downwards, for the three packets 1.19.4
// laid out differently from 1.19.3: the play login, whose registries are
// 1.19.3's own -- three to 1.19.4's six, since 1.19.4 is where the damage
// types and the armor trims appeared -- so this rewrite is built around what
// registryCodecs hands out for 1.19.3, the way the two steps above it are;
// the player position, to whose end 1.19.3 puts the dismount vehicle flag
// 1.19.4 took off; and the entity metadata, whose pose serializer 1.19.4's
// optional block state serializer pushed up one. 1.19.4 renumbered the play
// phase in both directions, which the id tables say, and everything else is
// wire-identical in 761 and 762, checked the same way; the rest of the bump
// is data: the three registries with 1.19.3's own content, a biome whose
// climate 1.19.3 spells its own way, and the block state table from its jar.
//
// The 1.19.3 step carries six, four downwards and two upwards, because
// 1.19.3 is where the player list and the login were reworked. Downwards:
// the two player list packets, which 1.19.1 reads as one packet under an
// action of its own -- the update goes out as an add of everything the entry
// carries, or as the one change it makes, and the remove as the remove --
// the entity metadata, whose pose serializer 1.19.3's long serializer
// pushed up one, and the play login, laid out alike but carrying 1.19.1's
// own registries, so this rewrite is built around what registryCodecs hands
// out for 1.19.1, the way the three steps above it are. Upwards: the login start, which 1.19.1 sends with the
// profile key 1.19.3 took off, and the encryption response, which a 1.19.1
// client holding that key answers with a signature rather than an encrypted
// challenge -- a signature this server has no key left to check, so the
// response goes on without a challenge and the connection lets it through on
// that version alone, on the session server's word. 1.19.3 renumbered the
// play phase in both directions, which the id tables say, and everything else
// is wire-identical in 760 and 761, checked the same way; the rest of the
// bump is data: the same three registries with 1.19.1's own content, and the
// block state table from its jar.
//
// The 1.19.1 step carries two, one each way, for the two packets 1.19.1
// laid out differently from 1.19: the play login, laid out alike but
// carrying 1.19's own registries, so this rewrite is built around what
// registryCodecs hands out for 1.19, the way the four steps above it are;
// and the login start, onto whose end 1.19.1 put the optional uuid. 1.19.1
// renumbered the play phase in both directions, which the id tables say,
// and everything else is wire-identical in 759 and 760, checked the same
// way; the rest of the bump is data: the same three registries with the
// chat types laid out 1.19's own way.
//
// The 1.19 step carries five, three downwards and two upwards, because 1.19
// is where the profile key arrived. Downwards: the play login, whose
// registries are 1.18.2's own -- two to 1.19's three, since 1.19 is where
// the chat types joined them -- and which 1.18.2 reads with the dimension
// type spelled out in it rather than named and with no death location on
// the end, so this rewrite is built around what registryCodecs hands out
// for 1.18.2, the registries and the dimension type both; the login
// success, onto which 1.19 put the profile's properties; and the player
// list, whose added player 1.19 gave the profile key. Upwards: the login
// start, onto which 1.19 put the optional profile key, and the encryption
// response, whose challenge 1.19 lets a client sign, with a flag in front
// saying whether it did. 1.19 renumbered the play phase in both directions,
// which the id tables say, and everything else is wire-identical in 758 and
// 759, checked the same way; the rest of the bump is data: the two
// registries with 1.18.2's own dimension type and biome, six tag sets to
// 1.19's ten, and the block state table from its jar.
//
// The 1.18.2 step carries one, downwards: the play login, whose registries
// and whose spelled-out dimension type are 1.18's own -- the same two
// registries, and the dimension type differing by one field, since 1.18.2
// is where tag keys appeared and the infiniburn field took its hash -- so
// this rewrite is built around what registryCodecs hands out for 1.18, the
// registries and the dimension type both. Nothing was renumbered and
// nothing else is laid out differently: every packet this server speaks is
// wire-identical in 757 and 758, checked the same way, and the block state
// table is byte-identical too; the rest of the bump is data: five tag sets
// to 1.18.2's six, since 1.18.2 is where the biomes came to have tags, and
// one block tag fewer.
//
// The 1.18 step carries two, downwards: the play login, from whose end
// 1.18's simulation distance comes off and whose registries and spelled-out
// dimension type are 1.17.1's own -- the same two registries, the biome
// carrying the depth and the scale 1.18 took off its codec -- so this
// rewrite is built around what registryCodecs hands out for 1.17.1, the
// registries and the dimension type both; and the chunk packet, which 1.18
// reworked whole: the light folded in, a biome container in every section,
// a palette of one for a section of one state, and every section sent,
// where 1.17.1 reads the light in a packet of its own, the biomes as one
// array, the smallest palette at four bits, and only the sections that hold
// a block behind a mask. Package world sends the light packet 1.17.1 reads
// ahead of each chunk, and the rewrite drops the light the chunk carries.
// 1.18 renumbered the end of the clientbound play phase, which the id
// tables say, and everything else is wire-identical in 756 and 757, checked
// the same way; the block state table is byte-identical too, and the rest
// of the bump is data: the same five tag sets with 1.17.1's own names.
//
// The 1.17.1 step carries one, downwards: the remove entities packet, which
// 1.17 alone reads as a single id rather than a list. The two clients'
// classes were compared whole: the protocol registration is the same list
// in the same order, so 755 numbers every packet as 756 does, and the other
// four packets 1.17.1 laid out anew -- the container content and slot, the
// container click and the book edit -- are none this server speaks. There
// is no data to the bump: the registries' codecs, the tags' names and the
// blocks are untouched, so 755 shares 756's of each.
//
// The 1.17 step carries six, all downwards, because 1.17 is where the world
// grew downwards and 1.16.4 holds sixteen sections from zero up: the play
// login, laid out alike around 1.16.4's own registries and a dimension type
// with no bounds to it; the chunk packet and the light packet ahead of it,
// whose sections 1.16.4 names by plain numbers rather than bit sets, cut
// down to the ones it holds, with the heightmaps brought down to match; the
// player position, without the dismount flag 1.17 put on its end; the spawn
// position this server's game event has been since the 1.20.3 step, without
// the angle 1.17 put on its end; and the remove entities packet, whose
// count the 1.17.1 step took off for 1.17 alone and which goes back on. The
// tags differ as well -- 1.16.4 reads four runs of them with no registry
// named -- and package gamedata encodes them that way, as it encodes them
// per version to begin with. Everything this server reads is laid out
// alike. The data is 1.16.4's own: its tags' names, and a block state table
// from before the caves and cliffs blocks.
//
// The 1.16.4 step carries none. 754 is the social interactions screen, which
// a client keeps to itself: 1.16.3 numbers every packet as 1.16.4 does and
// lays every one this server speaks out alike, the two jars' classes
// differing in nothing but how the login's public key is held before it is
// written as the same bytes. There is no data to the bump either: the
// codecs, the tags and the blocks report are the same, so 753 shares 754's
// of each.
//
// The 1.16.3 step carries none either, and has less to say for itself: 753
// is a fix to how mobs find their way. Of the 5,426 classes in the two jars,
// six differ -- the one that names the version, and the mob and its
// pathfinding -- and every other is 1.16.2's byte for byte, the connection
// protocol and every packet among them. The data is the same files, so 751
// shares 754's of everything as well.
//
// Below them all, the 1.14 step carries four, all downwards, because 1.14 is
// where the light left the chunk: the chunk with section light, whose two
// halves become the one chunk 1.13.2 reads, each section's light behind its
// blocks and no heightmaps; the play login, which 1.13.2 reads with the
// difficulty and without the view distance; the spawn position, whose block
// position 1.13.2 packs in another order; and the entity metadata, which has
// no pose on 1.13.2. The tags differ as well -- three runs, the entity types
// having none -- and package gamedata encodes them that way. Everything this
// server reads is laid out alike. The data is 1.13.2's own: its tags' names,
// and a block state table from before the village and pillage update.
//
// The 1.13.2 step below it carries none: 1.13.2 changed how an item stack is
// written, and no packet this server sends or reads carries one. Every
// packet class writes and reads the same fields as 1.13.1's, and the data is
// the same files and reports, so 401 shares 404's of everything.
//
// The 1.13.1 step below that carries none either: 1.13.1 changed how the
// game reaches its registries, and every packet this server sends or reads
// writes and reads the same fields as 1.13's. The data is 1.13's own: a
// block state table without the dead coral plants 1.13.1 added, and tags
// without the two it added.
//
// The 1.13 step at the bottom carries one, downwards, because 1.13 is where
// the flattening landed: the chunk with section light, which 1.12.2 reads as
// 1.13 does but for a count of nothing in front of the ids a section too
// varied for a palette names directly, and for its biomes, a byte each where
// 1.13 reads an int. The ids themselves are 1.12.2's block numbers and
// variants, which package world packs in place of 1.13's states. Every other
// packet this server sends or reads is laid out alike, and 1.12.2 has no
// tags to be sent.
//
// The 1.12.2 step below that carries one packet each way: the keep alive,
// whose id 1.12.2 made a long, and 1.12.1 reads and sends as a var int. The
// jars differ in nothing else on the wire: the two keep alives and the
// handshake, for the number in it, are the only packet classes 1.12.2
// changed, and every phase registers the same packets in the same order.
//
// The 1.12.1 step at the very bottom carries nothing: 1.12.1 reworked the
// recipe book, and the three packets it changed are the recipe book's, which
// this server neither sends nor reads. Every packet it does is the same
// class to the byte in the two jars, and only the play ids moved: see the
// tables above.
//
// The 1.12 step below it carries nothing either: 1.12 added the recipe book
// and the advancements, and the six packets it added are theirs, which this
// server neither sends nor reads. Every packet it does is the same class in
// the two jars but for a log call's shape or a Guava helper's name, as are
// the packet buffer, the chunk, its sections and their palettes and the
// entity metadata's serializers, and only the play ids moved: see the
// tables above. The blocks 1.12 added are the one thing 1.11.1 lacks on the
// wire, and package gamedata numbers a chunk without them.
//
// The 1.11.1 step at the very bottom carries nothing at all: 1.11.1 was a
// release of fixes, and the two jars register the same packets in the same
// order in every phase, each the same class with the names taken out, as
// are the packet buffer and the connection state. Not an id moved, and
// 1.11 registers the blocks 1.11.1 does, state for state.
func registerTransformers(packetRegistry *Registry, registryCodecs RegistryCodecSource) {
	// 26.4 appended a byte of options to the login success packet.
	packetRegistry.RegisterDowngrade(
		types.PhaseLogin,
		types.ProtocolVersions.MINECRAFT_26_4,
		reflect.TypeOf(clientboundLogin.LoginSuccessClientboundPacket{}),
		transformers.DowngradeLoginSuccessTo26_3,
	)

	// 26.4 took the hashed seed and the debug flag out of the play login's
	// spawn info.
	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_26_4,
		reflect.TypeOf(clientboundPlay.LoginClientboundPacket{}),
		transformers.DowngradePlayLoginTo26_3,
	)

	// 26.4's registry additions renumbered the player.
	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_26_4,
		reflect.TypeOf(clientboundPlay.AddEntityClientboundPacket{}),
		transformers.DowngradeAddEntityTo26_3,
	)

	// 26.4 put the head's yaw into the entity position sync.
	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_26_4,
		reflect.TypeOf(clientboundPlay.EntityPositionSyncClientboundPacket{}),
		transformers.DowngradeEntityPositionSyncTo26_3,
	)

	// 26.3 respelled the two game modes in the play login's spawn info: the
	// previous mode is an optional var int there where 26.2 reads a byte.
	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_26_3,
		reflect.TypeOf(clientboundPlay.LoginClientboundPacket{}),
		transformers.DowngradePlayLoginTo26_2,
	)

	// 26.3's registry additions renumbered the player.
	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_26_3,
		reflect.TypeOf(clientboundPlay.AddEntityClientboundPacket{}),
		transformers.DowngradeAddEntityTo26_2,
	)

	// 26.3 turned the entity position sync's point and delta movement into a
	// path, and gave the arm swing a packet of its own where 26.2 reads the
	// animate packet.
	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_26_3,
		reflect.TypeOf(clientboundPlay.EntityPositionSyncClientboundPacket{}),
		transformers.DowngradeEntityPositionSyncTo26_2,
	)

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_26_3,
		reflect.TypeOf(clientboundPlay.SwingAnimationClientboundPacket{}),
		transformers.DowngradeSwingAnimationTo26_2,
	)

	// 26.3 sends a bit set as bytes where 26.2 reads longs, and the four
	// light masks are bit sets: in the chunk packet, and in the light packet
	// 1.17.1 alone reads, which is built at 26.3 like everything else.
	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_26_3,
		reflect.TypeOf(clientboundPlay.LevelChunkWithLightClientboundPacket{}),
		transformers.DowngradeLevelChunkWithLightTo26_2,
	)

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_26_3,
		reflect.TypeOf(clientboundPlay.LightUpdateClientboundPacket{}),
		transformers.DowngradeLightUpdateTo26_2,
	)

	// The two packets a 26.2 client sends that 26.3 lays out differently: the
	// swing, which names a hand 26.3's punch does without, and the accept
	// teleportation, onto which 26.3 put the position and the rotation.
	packetRegistry.RegisterUpgrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_26_2,
		reflect.TypeOf(serverboundPlay.PunchServerboundPacket{}),
		transformers.UpgradePunchFrom26_2,
	)

	packetRegistry.RegisterUpgrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_26_2,
		reflect.TypeOf(serverboundPlay.AcceptTeleportationServerboundPacket{}),
		transformers.UpgradeAcceptTeleportationFrom26_2,
	)

	// 26.2 appended a session id to the login success packet.
	packetRegistry.RegisterDowngrade(
		types.PhaseLogin,
		types.ProtocolVersions.MINECRAFT_26_2,
		reflect.TypeOf(clientboundLogin.LoginSuccessClientboundPacket{}),
		transformers.DowngradeLoginSuccessTo26_1,
	)

	// 26.2 added the online mode flag to the play login packet.
	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_26_2,
		reflect.TypeOf(clientboundPlay.LoginClientboundPacket{}),
		transformers.DowngradePlayLoginTo26_1,
	)

	// The add entity packet names the player in each version's own entity type
	// registry, which 26.2's additions renumbered.
	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_26_2,
		reflect.TypeOf(clientboundPlay.AddEntityClientboundPacket{}),
		transformers.DowngradeAddEntityTo26_1,
	)

	// 1.21.11's registry additions renumbered the player too; 26.1 numbers it
	// as 1.21.11 does.
	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_21_11,
		reflect.TypeOf(clientboundPlay.AddEntityClientboundPacket{}),
		transformers.DowngradeAddEntityTo1_21_9,
	)

	// 1.21.9 reworked the add entity packet's velocity on top of renumbering
	// the player, and removed a metadata serializer that sat before the pose.
	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_21_9,
		reflect.TypeOf(clientboundPlay.AddEntityClientboundPacket{}),
		transformers.DowngradeAddEntityTo1_21_7,
	)

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_21_9,
		reflect.TypeOf(clientboundPlay.SetEntityDataClientboundPacket{}),
		transformers.DowngradeSetEntityDataTo1_21_7,
	)

	// 1.21.6's happy ghast renumbered the player one last time on the way down.
	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_21_6,
		reflect.TypeOf(clientboundPlay.AddEntityClientboundPacket{}),
		transformers.DowngradeAddEntityTo1_21_5,
	)

	// 1.21.5's potion split renumbered the player at the bottom of the chain,
	// and turned the chunk packet's heightmaps into a map.
	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_21_5,
		reflect.TypeOf(clientboundPlay.AddEntityClientboundPacket{}),
		transformers.DowngradeAddEntityTo1_21_4,
	)

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_21_5,
		reflect.TypeOf(clientboundPlay.LevelChunkWithLightClientboundPacket{}),
		transformers.DowngradeLevelChunkWithLightTo1_21_4,
	)

	// 1.21.4 retired an entity that sat before the player, and gave the player
	// list entry a hat.
	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_21_4,
		reflect.TypeOf(clientboundPlay.AddEntityClientboundPacket{}),
		transformers.DowngradeAddEntityTo1_21_2,
	)

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_21_4,
		reflect.TypeOf(clientboundPlay.PlayerInfoUpdateClientboundPacket{}),
		transformers.DowngradePlayerInfoUpdateTo1_21_2,
	)

	// 1.21.2 reworked movement on both sides of the wire, gave each wood its
	// own boat in front of the player, and touched the login twice.
	packetRegistry.RegisterDowngrade(
		types.PhaseLogin,
		types.ProtocolVersions.MINECRAFT_1_21_2,
		reflect.TypeOf(clientboundLogin.LoginSuccessClientboundPacket{}),
		transformers.DowngradeLoginSuccessTo1_21,
	)

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_21_2,
		reflect.TypeOf(clientboundPlay.LoginClientboundPacket{}),
		transformers.DowngradePlayLoginTo1_21,
	)

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_21_2,
		reflect.TypeOf(clientboundPlay.AddEntityClientboundPacket{}),
		transformers.DowngradeAddEntityTo1_21,
	)

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_21_2,
		reflect.TypeOf(clientboundPlay.PlayerInfoUpdateClientboundPacket{}),
		transformers.DowngradePlayerInfoUpdateTo1_21,
	)

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_21_2,
		reflect.TypeOf(clientboundPlay.PlayerPositionClientboundPacket{}),
		transformers.DowngradePlayerPositionTo1_21,
	)

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_21_2,
		reflect.TypeOf(clientboundPlay.EntityPositionSyncClientboundPacket{}),
		transformers.DowngradeEntityPositionSyncTo1_21,
	)

	// 1.20.5 reworked the login on both sides of the configuration phase,
	// added four entity types in front of the player and a metadata
	// serializer in front of the pose.
	packetRegistry.RegisterDowngrade(
		types.PhaseLogin,
		types.ProtocolVersions.MINECRAFT_1_20_5,
		reflect.TypeOf(clientboundLogin.EncryptionRequestClientboundPacket{}),
		transformers.DowngradeEncryptionRequestTo1_20_3,
	)

	packetRegistry.RegisterDowngrade(
		types.PhaseLogin,
		types.ProtocolVersions.MINECRAFT_1_20_5,
		reflect.TypeOf(clientboundLogin.LoginSuccessClientboundPacket{}),
		transformers.DowngradeLoginSuccessTo1_20_3,
	)

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_20_5,
		reflect.TypeOf(clientboundPlay.LoginClientboundPacket{}),
		transformers.DowngradePlayLoginTo1_20_3,
	)

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_20_5,
		reflect.TypeOf(clientboundPlay.AddEntityClientboundPacket{}),
		transformers.DowngradeAddEntityTo1_20_3,
	)

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_20_5,
		reflect.TypeOf(clientboundPlay.SetEntityDataClientboundPacket{}),
		transformers.DowngradeSetEntityDataTo1_20_3,
	)

	// 1.20.3 added two entity types in front of the player, and the game
	// event 1.20.2 reads as a default spawn position.
	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_20_3,
		reflect.TypeOf(clientboundPlay.AddEntityClientboundPacket{}),
		transformers.DowngradeAddEntityTo1_20_2,
	)

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_20_3,
		reflect.TypeOf(clientboundPlay.GameEventClientboundPacket{}),
		transformers.DowngradeGameEventTo1_20_2,
	)

	// 1.20.2 put the registries into the configuration phase and out of the
	// play login, folded the player into the add entity packet, and took the
	// root name off every NBT on the wire.
	var registryCodec1_20, registryCodec1_19_4, registryCodec1_19_3, registryCodec1_19_1, registryCodec1_19, registryCodec1_18_2, dimensionType1_18_2, registryCodec1_18, dimensionType1_18, registryCodec1_17_1, dimensionType1_17_1, registryCodec1_16_4, dimensionType1_16_4, dimensionTypes1_16_1, dimensionTypeName1_16_1 []byte
	if registryCodecs != nil {
		registryCodec1_20 = registryCodecs.RegistryCodecFor(types.ProtocolVersions.MINECRAFT_1_20)
		registryCodec1_19_4 = registryCodecs.RegistryCodecFor(types.ProtocolVersions.MINECRAFT_1_19_4)
		registryCodec1_19_3 = registryCodecs.RegistryCodecFor(types.ProtocolVersions.MINECRAFT_1_19_3)
		registryCodec1_19_1 = registryCodecs.RegistryCodecFor(types.ProtocolVersions.MINECRAFT_1_19_1)
		registryCodec1_19 = registryCodecs.RegistryCodecFor(types.ProtocolVersions.MINECRAFT_1_19)
		registryCodec1_18_2 = registryCodecs.RegistryCodecFor(types.ProtocolVersions.MINECRAFT_1_18_2)
		dimensionType1_18_2 = registryCodecs.DimensionTypeFor(types.ProtocolVersions.MINECRAFT_1_18_2)
		registryCodec1_18 = registryCodecs.RegistryCodecFor(types.ProtocolVersions.MINECRAFT_1_18)
		dimensionType1_18 = registryCodecs.DimensionTypeFor(types.ProtocolVersions.MINECRAFT_1_18)
		registryCodec1_17_1 = registryCodecs.RegistryCodecFor(types.ProtocolVersions.MINECRAFT_1_17_1)
		dimensionType1_17_1 = registryCodecs.DimensionTypeFor(types.ProtocolVersions.MINECRAFT_1_17_1)
		registryCodec1_16_4 = registryCodecs.RegistryCodecFor(types.ProtocolVersions.MINECRAFT_1_16_4)
		dimensionType1_16_4 = registryCodecs.DimensionTypeFor(types.ProtocolVersions.MINECRAFT_1_16_4)
		dimensionTypes1_16_1 = registryCodecs.RegistryCodecFor(types.ProtocolVersions.MINECRAFT_1_16_1)
		dimensionTypeName1_16_1 = registryCodecs.DimensionTypeFor(types.ProtocolVersions.MINECRAFT_1_16_1)
	}

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_20_2,
		reflect.TypeOf(clientboundPlay.LoginClientboundPacket{}),
		transformers.DowngradePlayLoginTo1_20(registryCodec1_20),
	)

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_20_2,
		reflect.TypeOf(clientboundPlay.AddEntityClientboundPacket{}),
		transformers.DowngradeAddEntityTo1_20,
	)

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_20_2,
		reflect.TypeOf(clientboundPlay.LevelChunkWithLightClientboundPacket{}),
		transformers.DowngradeLevelChunkWithLightTo1_20,
	)

	// 1.20 appended the portal cooldown to the play login, and took the trust
	// edges flag off the chunk packet's light data.
	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_20,
		reflect.TypeOf(clientboundPlay.LoginClientboundPacket{}),
		transformers.DowngradePlayLoginTo1_19_4(registryCodec1_19_4),
	)

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_20,
		reflect.TypeOf(clientboundPlay.LevelChunkWithLightClientboundPacket{}),
		transformers.DowngradeLevelChunkWithLightTo1_19_4,
	)

	// 1.19.4 is where the damage types and the armor trims joined the
	// registries a play login carries, where the player position lost its
	// dismount vehicle flag, and where the optional block state serializer
	// pushed the pose serializer up one.
	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_19_4,
		reflect.TypeOf(clientboundPlay.LoginClientboundPacket{}),
		transformers.DowngradePlayLoginTo1_19_3(registryCodec1_19_3),
	)

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_19_4,
		reflect.TypeOf(clientboundPlay.PlayerPositionClientboundPacket{}),
		transformers.DowngradePlayerPositionTo1_19_3,
	)

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_19_4,
		reflect.TypeOf(clientboundPlay.SetEntityDataClientboundPacket{}),
		transformers.DowngradeSetEntityDataTo1_19_3,
	)

	// 1.19.3 is where the player list packet was split in two and given its
	// mask of actions, and where the long serializer pushed the pose
	// serializer up one; the play login is laid out alike, with 1.19.1's own
	// registries in it.
	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_19_3,
		reflect.TypeOf(clientboundPlay.LoginClientboundPacket{}),
		transformers.DowngradePlayLoginTo1_19_1(registryCodec1_19_1),
	)

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_19_3,
		reflect.TypeOf(clientboundPlay.PlayerInfoUpdateClientboundPacket{}),
		transformers.DowngradePlayerInfoUpdateTo1_19_1,
	)

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_19_3,
		reflect.TypeOf(clientboundPlay.PlayerInfoRemoveClientboundPacket{}),
		transformers.DowngradePlayerInfoRemoveTo1_19_1,
	)

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_19_3,
		reflect.TypeOf(clientboundPlay.SetEntityDataClientboundPacket{}),
		transformers.DowngradeSetEntityDataTo1_19_1,
	)

	// 1.19.1 is where the chat types were reworked, and with them the one
	// registry a play login carries that 1.19 reads differently; the login
	// is laid out alike, with 1.19's own registries in it.
	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_19_1,
		reflect.TypeOf(clientboundPlay.LoginClientboundPacket{}),
		transformers.DowngradePlayLoginTo1_19(registryCodec1_19),
	)

	// 1.19 is where the profile key arrived: the login success took on the
	// profile's properties and the player list's added player the key, and
	// the play login is 1.18.2's own below it, with its registries, with the
	// dimension type spelled out and with no death location.
	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_19,
		reflect.TypeOf(clientboundPlay.LoginClientboundPacket{}),
		transformers.DowngradePlayLoginTo1_18_2(registryCodec1_18_2, dimensionType1_18_2),
	)

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_19,
		reflect.TypeOf(clientboundPlay.PlayerInfoUpdateClientboundPacket{}),
		transformers.DowngradePlayerInfoUpdateTo1_18_2,
	)

	packetRegistry.RegisterDowngrade(
		types.PhaseLogin,
		types.ProtocolVersions.MINECRAFT_1_19,
		reflect.TypeOf(clientboundLogin.LoginSuccessClientboundPacket{}),
		transformers.DowngradeLoginSuccessTo1_18_2,
	)

	// 1.18.2 is where tag keys arrived, and with them the hash on the
	// dimension type's infiniburn field: the play login is 1.18's own below
	// it, with its registries and with its dimension type spelled out.
	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_18_2,
		reflect.TypeOf(clientboundPlay.LoginClientboundPacket{}),
		transformers.DowngradePlayLoginTo1_18(registryCodec1_18, dimensionType1_18),
	)

	// 1.18 is where the world grew: the simulation distance joined the play
	// login, whose registries and dimension type are 1.17.1's own below it,
	// and the chunk packet took the light in, the biomes into its sections
	// and a palette of one, where 1.17.1 reads the light on its own, the
	// biomes as one array, the sections behind a mask and no palette under
	// four bits.
	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_18,
		reflect.TypeOf(clientboundPlay.LoginClientboundPacket{}),
		transformers.DowngradePlayLoginTo1_17_1(registryCodec1_17_1, dimensionType1_17_1),
	)

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_18,
		reflect.TypeOf(clientboundPlay.LevelChunkWithLightClientboundPacket{}),
		transformers.DowngradeLevelChunkWithLightTo1_17_1,
	)

	// 1.17.1 put the remove entities packet back to a list of ids, where
	// 1.17 alone reads one id to a packet.
	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_17_1,
		reflect.TypeOf(clientboundPlay.RemoveEntitiesClientboundPacket{}),
		transformers.DowngradeRemoveEntitiesTo1_17,
	)

	// 1.17 is where the world grew downwards: the dimension type took on its
	// bounds, and the chunk and its light came to name their sections by bit
	// sets, where 1.16.4 holds sixteen sections from zero up behind masks
	// that are plain numbers. It is also where the player position took on
	// its dismount flag and the spawn position its angle, and the one
	// version whose entity removal 1.16.4 does not read, the count going
	// back in front.
	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_17,
		reflect.TypeOf(clientboundPlay.LoginClientboundPacket{}),
		transformers.DowngradePlayLoginTo1_16_4(registryCodec1_16_4, dimensionType1_16_4),
	)

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_17,
		reflect.TypeOf(clientboundPlay.LevelChunkWithLightClientboundPacket{}),
		transformers.DowngradeLevelChunkTo1_16_4,
	)

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_17,
		reflect.TypeOf(clientboundPlay.LightUpdateClientboundPacket{}),
		transformers.DowngradeLightUpdateTo1_16_4,
	)

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_17,
		reflect.TypeOf(clientboundPlay.PlayerPositionClientboundPacket{}),
		transformers.DowngradePlayerPositionTo1_16_4,
	)

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_17,
		reflect.TypeOf(clientboundPlay.GameEventClientboundPacket{}),
		transformers.DowngradeSetDefaultSpawnPositionTo1_16_4,
	)

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_17,
		reflect.TypeOf(clientboundPlay.RemoveEntitiesClientboundPacket{}),
		transformers.DowngradeRemoveEntitiesTo1_16_4,
	)

	// 1.16.2 is where the biomes became data and joined the dimension types
	// in the play login, which 1.16.1 reads the dimension types out of alone
	// and is put into one of by name. It is also where the chunk packet lost
	// its second flag and its biomes took on a count.
	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_16_2,
		reflect.TypeOf(clientboundPlay.LoginClientboundPacket{}),
		transformers.DowngradePlayLoginTo1_16_1(dimensionTypes1_16_1, dimensionTypeName1_16_1),
	)

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_16_2,
		reflect.TypeOf(clientboundPlay.LevelChunkWithLightClientboundPacket{}),
		transformers.DowngradeLevelChunkTo1_16_1,
	)

	// 1.16 is where the dimensions became data and went into the play login,
	// which 1.15.2 is put into one of by number and told nothing else of. It
	// is also where the login success took to holding the uuid as its bytes
	// rather than as text, where a packed entry stopped crossing from one
	// long into the next, which the chunk's blocks and heightmaps are made
	// of, where the chunk packet took on its second flag, and where the light
	// took on its trust edges flag.
	packetRegistry.RegisterDowngrade(
		types.PhaseLogin,
		types.ProtocolVersions.MINECRAFT_1_16,
		reflect.TypeOf(clientboundLogin.LoginSuccessClientboundPacket{}),
		transformers.DowngradeLoginSuccessTo1_15_2,
	)

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_16,
		reflect.TypeOf(clientboundPlay.LoginClientboundPacket{}),
		transformers.DowngradePlayLoginTo1_15_2,
	)

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_16,
		reflect.TypeOf(clientboundPlay.LevelChunkWithLightClientboundPacket{}),
		transformers.DowngradeLevelChunkTo1_15_2,
	)

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_16,
		reflect.TypeOf(clientboundPlay.LightUpdateClientboundPacket{}),
		transformers.DowngradeLightUpdateTo1_15_2,
	)

	// 1.15 is where the biomes of a chunk took on a height and moved out of
	// the end of its sections into the packet itself, where the play login
	// took on the seed and the flag for the death screen, and where the add
	// player packet -- which the add entity packet is by now -- lost the
	// entity metadata 1.14.4 reads off its end.
	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_15,
		reflect.TypeOf(clientboundPlay.LoginClientboundPacket{}),
		transformers.DowngradePlayLoginTo1_14_4,
	)

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_15,
		reflect.TypeOf(clientboundPlay.LevelChunkWithLightClientboundPacket{}),
		transformers.DowngradeLevelChunkTo1_14_4,
	)

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_15,
		reflect.TypeOf(clientboundPlay.AddEntityClientboundPacket{}),
		transformers.DowngradeAddPlayerTo1_14_4,
	)

	// 1.14 is where the light left the chunk for a packet of its own and the
	// heightmaps went on the wire, where the play login lost the difficulty
	// and took on the view distance, where a block position came to keep its
	// height in its lowest bits, and where an entity took on a pose.
	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_14,
		reflect.TypeOf(clientboundPlay.LoginClientboundPacket{}),
		transformers.DowngradePlayLoginTo1_13_2,
	)

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_14,
		reflect.TypeOf(clientboundPlay.GameEventClientboundPacket{}),
		transformers.DowngradeSetDefaultSpawnPositionTo1_13_2,
	)

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_14,
		reflect.TypeOf(clientboundPlay.SetEntityDataClientboundPacket{}),
		transformers.DowngradeSetEntityDataTo1_13_2,
	)

	registerSectionLightTransformers(packetRegistry)

	// 1.9.1 made the play login's dimension an int; 1.9 reads a byte.
	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_9_1,
		reflect.TypeOf(clientboundPlay.LoginClientboundPacket{}),
		transformers.DowngradePlayLoginTo1_9,
	)

	// 1.12.2 made the keep alive's id a long; 1.12.1 reads a var int.
	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_12_2,
		reflect.TypeOf(clientboundCommon.KeepAliveClientboundPacket{}),
		transformers.DowngradeKeepAliveTo1_12_1,
	)

	// 1.7.6 renumbered nothing and put the skin on the spawn player: see
	// the 1.7.6 step's transformer. 1.7.2 reads the position straight
	// behind the name.
	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_7_6,
		reflect.TypeOf(clientboundPlay.AddEntityClientboundPacket{}),
		transformers.DowngradeAddEntityTo1_7_2,
	)

	// 1.8 renumbered nothing and rewrote much: see the 1.8 step's
	// transformers. Downwards, the keep alive's id became a var int, the
	// encryption request counts its arrays with var ints, the play login
	// took on the reduced debug flag, the spawn position packed its
	// coordinates into a long, the player position moved from the eyes to
	// the feet and ended in relative flags, the spawn player lost the name
	// and the properties to the player list, which was rebuilt around
	// actions and uuids, the entity removal, the teleport, the head rotation
	// and the entity metadata took their entity ids as var ints, the
	// teleport took on an on-ground flag, and the chunk's bulk stopped
	// deflating its bytes and carries a block as a short. The spawn player
	// and the player list share what the 1.8 step remembers of the profiles.
	profiles := transformers.NewProfileCache1_7_6()

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_8,
		reflect.TypeOf(clientboundCommon.KeepAliveClientboundPacket{}),
		transformers.DowngradeKeepAliveTo1_7_6,
	)

	packetRegistry.RegisterDowngrade(
		types.PhaseLogin,
		types.ProtocolVersions.MINECRAFT_1_8,
		reflect.TypeOf(clientboundLogin.EncryptionRequestClientboundPacket{}),
		transformers.DowngradeEncryptionRequestTo1_7_6,
	)

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_8,
		reflect.TypeOf(clientboundPlay.LoginClientboundPacket{}),
		transformers.DowngradePlayLoginTo1_7_6,
	)

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_8,
		reflect.TypeOf(clientboundPlay.GameEventClientboundPacket{}),
		transformers.DowngradeSetDefaultSpawnPositionTo1_7_6,
	)

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_8,
		reflect.TypeOf(clientboundPlay.PlayerPositionClientboundPacket{}),
		transformers.DowngradePlayerPositionTo1_7_6,
	)

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_8,
		reflect.TypeOf(clientboundPlay.PlayerInfoUpdateClientboundPacket{}),
		transformers.DowngradePlayerInfoUpdateTo1_7_6(profiles),
	)

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_8,
		reflect.TypeOf(clientboundPlay.PlayerInfoRemoveClientboundPacket{}),
		transformers.DowngradePlayerInfoRemoveTo1_7_6(profiles),
	)

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_8,
		reflect.TypeOf(clientboundPlay.AddEntityClientboundPacket{}),
		transformers.DowngradeAddEntityTo1_7_6(profiles),
	)

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_8,
		reflect.TypeOf(clientboundPlay.RemoveEntitiesClientboundPacket{}),
		transformers.DowngradeRemoveEntitiesTo1_7_6,
	)

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_8,
		reflect.TypeOf(clientboundPlay.EntityPositionSyncClientboundPacket{}),
		transformers.DowngradeEntityPositionSyncTo1_7_6,
	)

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_8,
		reflect.TypeOf(clientboundPlay.RotateHeadClientboundPacket{}),
		transformers.DowngradeRotateHeadTo1_7_6,
	)

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_8,
		reflect.TypeOf(clientboundPlay.SetEntityDataClientboundPacket{}),
		transformers.DowngradeSetEntityDataTo1_7_6,
	)

	// Upwards, the keep alive's id, the encryption response's arrays, the
	// two heights a 1.7.6 client sends in its moves, the swing with an entity
	// and an animation in it, the player command's numbering and the player
	// input's two booleans.
	packetRegistry.RegisterUpgrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_7_6,
		reflect.TypeOf(serverboundCommon.KeepAliveServerboundPacket{}),
		transformers.UpgradeKeepAliveFrom1_7_6,
	)

	packetRegistry.RegisterUpgrade(
		types.PhaseLogin,
		types.ProtocolVersions.MINECRAFT_1_7_6,
		reflect.TypeOf(login.EncryptionResponseServerboundPacket{}),
		transformers.UpgradeEncryptionResponseFrom1_7_6,
	)

	packetRegistry.RegisterUpgrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_7_6,
		reflect.TypeOf(serverboundPlay.MovePlayerPositionServerboundPacket{}),
		transformers.UpgradeMovePlayerPositionFrom1_7_6,
	)

	packetRegistry.RegisterUpgrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_7_6,
		reflect.TypeOf(serverboundPlay.MovePlayerPositionRotationServerboundPacket{}),
		transformers.UpgradeMovePlayerPositionRotationFrom1_7_6,
	)

	packetRegistry.RegisterUpgrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_7_6,
		reflect.TypeOf(serverboundPlay.PunchServerboundPacket{}),
		transformers.UpgradePunchFrom1_7_6,
	)

	packetRegistry.RegisterUpgrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_7_6,
		reflect.TypeOf(serverboundPlay.PlayerCommandServerboundPacket{}),
		transformers.UpgradePlayerCommandFrom1_7_6,
	)

	packetRegistry.RegisterUpgrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_7_6,
		reflect.TypeOf(serverboundPlay.PlayerInputServerboundPacket{}),
		transformers.UpgradePlayerInputFrom1_7_6,
	)

	// 1.9 put the teleport id on the player position, carried the spawn
	// player's and the teleport's position as doubles where 1.8 reads ints
	// of thirty-seconds of a block, took the held item off the spawn player,
	// and gave the entity metadata its serializers.
	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_9,
		reflect.TypeOf(clientboundPlay.PlayerPositionClientboundPacket{}),
		transformers.DowngradePlayerPositionTo1_8,
	)

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_9,
		reflect.TypeOf(clientboundPlay.EntityPositionSyncClientboundPacket{}),
		transformers.DowngradeEntityPositionSyncTo1_8,
	)

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_9,
		reflect.TypeOf(clientboundPlay.AddEntityClientboundPacket{}),
		transformers.DowngradeAddEntityTo1_8,
	)

	packetRegistry.RegisterDowngrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_9,
		reflect.TypeOf(clientboundPlay.SetEntityDataClientboundPacket{}),
		transformers.DowngradeSetEntityDataTo1_8,
	)

	// differently. An upgrade is registered against the version the client
	// sent it at.
	packetRegistry.RegisterUpgrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_21,
		reflect.TypeOf(serverboundPlay.PlayerInputServerboundPacket{}),
		transformers.UpgradePlayerInputFrom1_21,
	)

	packetRegistry.RegisterUpgrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_21_5,
		reflect.TypeOf(serverboundPlay.PlayerCommandServerboundPacket{}),
		transformers.UpgradePlayerCommandFrom1_21_5,
	)

	packetRegistry.RegisterUpgrade(
		types.PhaseLogin,
		types.ProtocolVersions.MINECRAFT_1_20,
		reflect.TypeOf(login.LoginStartServerboundPacket{}),
		transformers.UpgradeLoginStartFrom1_20,
	)

	// 1.19.3 took the profile key off the login start, and with it the
	// client's way of signing the encryption challenge.
	packetRegistry.RegisterUpgrade(
		types.PhaseLogin,
		types.ProtocolVersions.MINECRAFT_1_19_1,
		reflect.TypeOf(login.LoginStartServerboundPacket{}),
		transformers.UpgradeLoginStartFrom1_19_1,
	)

	packetRegistry.RegisterUpgrade(
		types.PhaseLogin,
		types.ProtocolVersions.MINECRAFT_1_19_1,
		reflect.TypeOf(login.EncryptionResponseServerboundPacket{}),
		transformers.UpgradeEncryptionResponseFrom1_19_1,
	)

	// 1.19.1 put the optional uuid onto the end of the login start, behind
	// the profile key 1.19 already sends.
	packetRegistry.RegisterUpgrade(
		types.PhaseLogin,
		types.ProtocolVersions.MINECRAFT_1_19,
		reflect.TypeOf(login.LoginStartServerboundPacket{}),
		transformers.UpgradeLoginStartFrom1_19,
	)

	// 1.19 put the optional profile key onto the end of the login start, and
	// a flag in front of the encryption response's challenge saying whether
	// the client signed it instead; 1.18.2 has neither.
	packetRegistry.RegisterUpgrade(
		types.PhaseLogin,
		types.ProtocolVersions.MINECRAFT_1_18_2,
		reflect.TypeOf(login.LoginStartServerboundPacket{}),
		transformers.UpgradeLoginStartFrom1_18_2,
	)

	packetRegistry.RegisterUpgrade(
		types.PhaseLogin,
		types.ProtocolVersions.MINECRAFT_1_18_2,
		reflect.TypeOf(login.EncryptionResponseServerboundPacket{}),
		transformers.UpgradeEncryptionResponseFrom1_18_2,
	)

	// 1.12.1 sends the keep alive's id as a var int, which 1.12.2 reads as a
	// long.
	packetRegistry.RegisterUpgrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_12_1,
		reflect.TypeOf(serverboundCommon.KeepAliveServerboundPacket{}),
		transformers.UpgradeKeepAliveFrom1_12_1,
	)

	// 1.8 sends the swing with no hand in it, and numbers the player
	// command's last action one lower than 1.9.
	packetRegistry.RegisterUpgrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_8,
		reflect.TypeOf(serverboundPlay.PunchServerboundPacket{}),
		transformers.UpgradePunchFrom1_8,
	)

	packetRegistry.RegisterUpgrade(
		types.PhasePlay,
		types.ProtocolVersions.MINECRAFT_1_8,
		reflect.TypeOf(serverboundPlay.PlayerCommandServerboundPacket{}),
		transformers.UpgradePlayerCommandFrom1_8,
	)
}
