package handlers

import (
	"errors"
	"fmt"
	clientboundConfiguration "github.com/Shonz1/go-void-limbo/packets/clientbound/configuration"
	"github.com/Shonz1/go-void-limbo/packets/serverbound/login"
	"github.com/Shonz1/go-void-limbo/types"
)

// serverBrand is what this server calls itself to a client that asks, which is
// shown on the client's debug screen and nowhere else.
const serverBrand = "go-void-limbo"

// HandleLoginAcknowledgedServerboundPacket moves a client that has read its
// login success into configuration and sends it what that phase carries. A
// client from before the configuration phase never sends this: its login
// success leads straight into play, and what is sent here reaches it there.
func HandleLoginAcknowledgedServerboundPacket(client types.Client, packet types.ServerboundPacket) error {
	_, ok := packet.(*login.LoginAcknowledgedServerboundPacket)
	if !ok {
		return fmt.Errorf("expected *login.LoginAcknowledgedServerboundPacket, got %T", packet)
	}

	// The acknowledgement is only an answer on a connection that was sent
	// something to acknowledge. A client can send it at any point of the
	// login, an encryption request it never answered included, and moving it
	// on from there would be letting it in under whatever name it claimed
	// with nobody having vouched for it.
	if !client.LoginSucceeded() {
		return errors.New("login acknowledged before the login succeeded")
	}

	// A client that defers compression framed this packet the plain way and
	// frames everything after it for the threshold it was announced, in both
	// directions, so the switch comes before anything else is read or written.
	if client.ProtocolVersion().DefersCompression() && client.ProtocolVersion().HasCompression() {
		if err := client.ApplyCompression(); err != nil {
			return fmt.Errorf("failed to apply compression: %w", err)
		}
	}

	// The phase has to move first: WritePacket resolves the packet id from the
	// phase the client is currently in, and finish configuration is only
	// registered for the configuration phase.
	client.SetPhase(types.PhaseConfiguration)

	// A client that expects a brand is named one before anything else, as a
	// vanilla server does: its debug screen cannot be opened without it.
	if client.ProtocolVersion().ExpectsServerBrand() {
		brand, err := clientboundConfiguration.NewBrandPayload(serverBrand)
		if err != nil {
			return fmt.Errorf("failed to build the server brand: %w", err)
		}

		if err := client.WritePacket(brand); err != nil {
			return err
		}
	}

	// The client assembles its registries from these packets and needs them
	// before it can make sense of anything the play phase refers to by id, so
	// they go out before it is told configuration is over.
	for _, registry := range client.RegistryPackets() {
		if err := client.WritePacket(registry); err != nil {
			return err
		}
	}

	// The limbo has nothing left to configure once the registries are sent.
	finishConfiguration := clientboundConfiguration.FinishConfigurationClientboundPacket{}

	return client.WritePacket(&finishConfiguration)
}
