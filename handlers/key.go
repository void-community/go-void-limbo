package handlers

import (
	"errors"
	"fmt"
	clientboundLogin "github.com/Shonz1/go-void-limbo/packets/clientbound/login"
	"github.com/Shonz1/go-void-limbo/packets/serverbound/login"
	"github.com/Shonz1/go-void-limbo/types"
)

// HandleKeyServerboundPacket takes a 26.4 client's half of the key exchange,
// and settles who the client is before a byte of the connection is encrypted.
//
// The order is the reverse of the older login's, where the cipher went on
// first and Mojang was asked behind it. Here the keys are derived and the
// client's digest checked, the session server is asked about the login those
// keys name, and only a login it vouches for is told to start encrypting. So
// a client that is turned away is told why in the clear, which it is still
// reading.
func HandleKeyServerboundPacket(client types.Client, packet types.ServerboundPacket) error {
	key, ok := packet.(*login.KeyServerboundPacket)
	if !ok {
		return fmt.Errorf("expected *login.KeyServerboundPacket, got %T", packet)
	}

	if err := client.CompleteKeyExchange(key.PublicKey, key.Signature); err != nil {
		return fmt.Errorf("failed to complete the key exchange: %w", err)
	}

	profile, err := client.Authenticate()
	if err != nil {
		if writeErr := client.WritePacket(&clientboundLogin.DisconnectClientboundPacket{Reason: authenticationFailureReason}); writeErr != nil {
			return errors.Join(err, writeErr)
		}

		return fmt.Errorf("failed to authenticate %s: %w", client.Profile().Username, err)
	}

	// From here the profile is Mojang's rather than the client's, and it waits
	// on the connection for the acknowledgement that lets the login go on.
	client.SetProfile(profile)

	// The last packet this end sends in the clear. The client starts
	// decrypting on reading it and encrypting once it has answered, and this
	// end does both when the answer arrives.
	return client.WritePacket(&clientboundLogin.ApplyOptionsClientboundPacket{Options: clientboundLogin.ConnectionOptionEncryption})
}

// HandleOptionsAppliedServerboundPacket puts the connection under the keys the
// exchange derived, now that the client has said it is doing the same, and
// finishes the login behind the cipher.
func HandleOptionsAppliedServerboundPacket(client types.Client, packet types.ServerboundPacket) error {
	if _, ok := packet.(*login.OptionsAppliedServerboundPacket); !ok {
		return fmt.Errorf("expected *login.OptionsAppliedServerboundPacket, got %T", packet)
	}

	// Refused unless a key exchange was completed and the session server
	// vouched for it, so an acknowledgement nobody asked for is the end of
	// the connection rather than a login.
	if err := client.ApplyEncryption(); err != nil {
		return fmt.Errorf("failed to apply encryption: %w", err)
	}

	return completeLogin(client, client.Profile())
}
