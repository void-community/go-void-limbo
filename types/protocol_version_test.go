package types

import "testing"

func TestGetProtocolVersionById(t *testing.T) {
	cases := []struct {
		name string
		id   ProtocolId
		want ProtocolVersion
	}{
		{"zero", ProtocolVersions.ZERO.ID, ProtocolVersions.ZERO},
		{"minecraft_1_7_2", ProtocolVersions.MINECRAFT_1_7_2.ID, ProtocolVersions.MINECRAFT_1_7_2},
		{"minecraft_1_7_6", ProtocolVersions.MINECRAFT_1_7_6.ID, ProtocolVersions.MINECRAFT_1_7_6},
		{"minecraft_1_8", ProtocolVersions.MINECRAFT_1_8.ID, ProtocolVersions.MINECRAFT_1_8},
		{"minecraft_1_9", ProtocolVersions.MINECRAFT_1_9.ID, ProtocolVersions.MINECRAFT_1_9},
		{"minecraft_1_9_1", ProtocolVersions.MINECRAFT_1_9_1.ID, ProtocolVersions.MINECRAFT_1_9_1},
		{"minecraft_1_9_2", ProtocolVersions.MINECRAFT_1_9_2.ID, ProtocolVersions.MINECRAFT_1_9_2},
		{"minecraft_1_9_3", ProtocolVersions.MINECRAFT_1_9_3.ID, ProtocolVersions.MINECRAFT_1_9_3},
		{"minecraft_1_10", ProtocolVersions.MINECRAFT_1_10.ID, ProtocolVersions.MINECRAFT_1_10},
		{"minecraft_1_11", ProtocolVersions.MINECRAFT_1_11.ID, ProtocolVersions.MINECRAFT_1_11},
		{"minecraft_1_11_1", ProtocolVersions.MINECRAFT_1_11_1.ID, ProtocolVersions.MINECRAFT_1_11_1},
		{"minecraft_1_12", ProtocolVersions.MINECRAFT_1_12.ID, ProtocolVersions.MINECRAFT_1_12},
		{"minecraft_1_12_1", ProtocolVersions.MINECRAFT_1_12_1.ID, ProtocolVersions.MINECRAFT_1_12_1},
		{"minecraft_1_12_2", ProtocolVersions.MINECRAFT_1_12_2.ID, ProtocolVersions.MINECRAFT_1_12_2},
		{"minecraft_1_13", ProtocolVersions.MINECRAFT_1_13.ID, ProtocolVersions.MINECRAFT_1_13},
		{"minecraft_1_13_1", ProtocolVersions.MINECRAFT_1_13_1.ID, ProtocolVersions.MINECRAFT_1_13_1},
		{"minecraft_1_13_2", ProtocolVersions.MINECRAFT_1_13_2.ID, ProtocolVersions.MINECRAFT_1_13_2},
		{"minecraft_1_14", ProtocolVersions.MINECRAFT_1_14.ID, ProtocolVersions.MINECRAFT_1_14},
		{"minecraft_1_14_1", ProtocolVersions.MINECRAFT_1_14_1.ID, ProtocolVersions.MINECRAFT_1_14_1},
		{"minecraft_1_14_2", ProtocolVersions.MINECRAFT_1_14_2.ID, ProtocolVersions.MINECRAFT_1_14_2},
		{"minecraft_1_14_3", ProtocolVersions.MINECRAFT_1_14_3.ID, ProtocolVersions.MINECRAFT_1_14_3},
		{"minecraft_1_14_4", ProtocolVersions.MINECRAFT_1_14_4.ID, ProtocolVersions.MINECRAFT_1_14_4},
		{"minecraft_1_15", ProtocolVersions.MINECRAFT_1_15.ID, ProtocolVersions.MINECRAFT_1_15},
		{"minecraft_1_15_1", ProtocolVersions.MINECRAFT_1_15_1.ID, ProtocolVersions.MINECRAFT_1_15_1},
		{"minecraft_1_15_2", ProtocolVersions.MINECRAFT_1_15_2.ID, ProtocolVersions.MINECRAFT_1_15_2},
		{"minecraft_1_16", ProtocolVersions.MINECRAFT_1_16.ID, ProtocolVersions.MINECRAFT_1_16},
		{"minecraft_1_16_1", ProtocolVersions.MINECRAFT_1_16_1.ID, ProtocolVersions.MINECRAFT_1_16_1},
		{"minecraft_1_16_2", ProtocolVersions.MINECRAFT_1_16_2.ID, ProtocolVersions.MINECRAFT_1_16_2},
		{"minecraft_1_16_3", ProtocolVersions.MINECRAFT_1_16_3.ID, ProtocolVersions.MINECRAFT_1_16_3},
		{"minecraft_1_16_4", ProtocolVersions.MINECRAFT_1_16_4.ID, ProtocolVersions.MINECRAFT_1_16_4},
		{"minecraft_1_17", ProtocolVersions.MINECRAFT_1_17.ID, ProtocolVersions.MINECRAFT_1_17},
		{"minecraft_1_17_1", ProtocolVersions.MINECRAFT_1_17_1.ID, ProtocolVersions.MINECRAFT_1_17_1},
		{"minecraft_1_18", ProtocolVersions.MINECRAFT_1_18.ID, ProtocolVersions.MINECRAFT_1_18},
		{"minecraft_1_18_2", ProtocolVersions.MINECRAFT_1_18_2.ID, ProtocolVersions.MINECRAFT_1_18_2},
		{"minecraft_1_19", ProtocolVersions.MINECRAFT_1_19.ID, ProtocolVersions.MINECRAFT_1_19},
		{"minecraft_1_19_1", ProtocolVersions.MINECRAFT_1_19_1.ID, ProtocolVersions.MINECRAFT_1_19_1},
		{"minecraft_1_19_3", ProtocolVersions.MINECRAFT_1_19_3.ID, ProtocolVersions.MINECRAFT_1_19_3},
		{"minecraft_1_19_4", ProtocolVersions.MINECRAFT_1_19_4.ID, ProtocolVersions.MINECRAFT_1_19_4},
		{"minecraft_1_20", ProtocolVersions.MINECRAFT_1_20.ID, ProtocolVersions.MINECRAFT_1_20},
		{"minecraft_1_20_2", ProtocolVersions.MINECRAFT_1_20_2.ID, ProtocolVersions.MINECRAFT_1_20_2},
		{"minecraft_1_20_3", ProtocolVersions.MINECRAFT_1_20_3.ID, ProtocolVersions.MINECRAFT_1_20_3},
		{"minecraft_1_20_5", ProtocolVersions.MINECRAFT_1_20_5.ID, ProtocolVersions.MINECRAFT_1_20_5},
		{"minecraft_1_21", ProtocolVersions.MINECRAFT_1_21.ID, ProtocolVersions.MINECRAFT_1_21},
		{"minecraft_1_21_2", ProtocolVersions.MINECRAFT_1_21_2.ID, ProtocolVersions.MINECRAFT_1_21_2},
		{"minecraft_1_21_4", ProtocolVersions.MINECRAFT_1_21_4.ID, ProtocolVersions.MINECRAFT_1_21_4},
		{"minecraft_1_21_5", ProtocolVersions.MINECRAFT_1_21_5.ID, ProtocolVersions.MINECRAFT_1_21_5},
		{"minecraft_1_21_6", ProtocolVersions.MINECRAFT_1_21_6.ID, ProtocolVersions.MINECRAFT_1_21_6},
		{"minecraft_1_21_7", ProtocolVersions.MINECRAFT_1_21_7.ID, ProtocolVersions.MINECRAFT_1_21_7},
		{"minecraft_1_21_9", ProtocolVersions.MINECRAFT_1_21_9.ID, ProtocolVersions.MINECRAFT_1_21_9},
		{"minecraft_1_21_11", ProtocolVersions.MINECRAFT_1_21_11.ID, ProtocolVersions.MINECRAFT_1_21_11},
		{"minecraft_26_1", ProtocolVersions.MINECRAFT_26_1.ID, ProtocolVersions.MINECRAFT_26_1},
		{"minecraft_26_2", ProtocolVersions.MINECRAFT_26_2.ID, ProtocolVersions.MINECRAFT_26_2},
		{"minecraft_26_3", ProtocolVersions.MINECRAFT_26_3.ID, ProtocolVersions.MINECRAFT_26_3},
		{"minecraft_26_4", ProtocolVersions.MINECRAFT_26_4.ID, ProtocolVersions.MINECRAFT_26_4},
		{"unknown falls back to zero", 9999, ProtocolVersions.ZERO},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := GetProtocolVersionById(c.id)
			if got.ID != c.want.ID {
				t.Errorf("GetProtocolVersionById(%d) = %+v, want %+v", c.id, got, c.want)
			}
		})
	}
}

// The chain has to be in order, since the transformers registered for a step
// are looked up by the version on one side of it.
func TestSupportedProtocolVersionsAreOldestFirst(t *testing.T) {
	for i := 1; i < len(SupportedProtocolVersions); i++ {
		if SupportedProtocolVersions[i].ID <= SupportedProtocolVersions[i-1].ID {
			t.Errorf("protocol %d does not come after %d", SupportedProtocolVersions[i].ID, SupportedProtocolVersions[i-1].ID)
		}
	}

	if LatestProtocolVersion.ID != SupportedProtocolVersions[len(SupportedProtocolVersions)-1].ID {
		t.Errorf("the latest version is %d, which is not the end of the chain", LatestProtocolVersion.ID)
	}
}

func TestNextProtocolVersion(t *testing.T) {
	next, ok := NextProtocolVersion(ProtocolVersions.MINECRAFT_26_3)
	if !ok {
		t.Fatal("expected a version above 26.3")
	}

	if next.ID != ProtocolVersions.MINECRAFT_26_4.ID {
		t.Errorf("expected 26.4 above 26.3, got %d", next.ID)
	}

	if _, ok := NextProtocolVersion(LatestProtocolVersion); ok {
		t.Error("expected nothing above the latest version")
	}

	if _, ok := NextProtocolVersion(ProtocolVersions.ZERO); ok {
		t.Error("expected nothing above a version that is not on the chain")
	}
}

func TestPreviousProtocolVersion(t *testing.T) {
	previous, ok := PreviousProtocolVersion(ProtocolVersions.MINECRAFT_26_4)
	if !ok {
		t.Fatal("expected a version below 26.4")
	}

	if previous.ID != ProtocolVersions.MINECRAFT_26_3.ID {
		t.Errorf("expected 26.3 below 26.4, got %d", previous.ID)
	}

	previous, ok = PreviousProtocolVersion(ProtocolVersions.MINECRAFT_26_3)
	if !ok {
		t.Fatal("expected a version below 26.3")
	}

	if previous.ID != ProtocolVersions.MINECRAFT_26_2.ID {
		t.Errorf("expected 26.2 below 26.3, got %d", previous.ID)
	}

	previous, ok = PreviousProtocolVersion(ProtocolVersions.MINECRAFT_26_1)
	if !ok {
		t.Fatal("expected a version below 26.1")
	}

	if previous.ID != ProtocolVersions.MINECRAFT_1_21_11.ID {
		t.Errorf("expected 1.21.11 below 26.1, got %d", previous.ID)
	}

	previous, ok = PreviousProtocolVersion(ProtocolVersions.MINECRAFT_1_21_11)
	if !ok {
		t.Fatal("expected a version below 1.21.11")
	}

	if previous.ID != ProtocolVersions.MINECRAFT_1_21_9.ID {
		t.Errorf("expected 1.21.9 below 1.21.11, got %d", previous.ID)
	}

	previous, ok = PreviousProtocolVersion(ProtocolVersions.MINECRAFT_1_21_9)
	if !ok {
		t.Fatal("expected a version below 1.21.9")
	}

	if previous.ID != ProtocolVersions.MINECRAFT_1_21_7.ID {
		t.Errorf("expected 1.21.7 below 1.21.9, got %d", previous.ID)
	}

	previous, ok = PreviousProtocolVersion(ProtocolVersions.MINECRAFT_1_21_7)
	if !ok {
		t.Fatal("expected a version below 1.21.7")
	}

	if previous.ID != ProtocolVersions.MINECRAFT_1_21_6.ID {
		t.Errorf("expected 1.21.6 below 1.21.7, got %d", previous.ID)
	}

	previous, ok = PreviousProtocolVersion(ProtocolVersions.MINECRAFT_1_21_6)
	if !ok {
		t.Fatal("expected a version below 1.21.6")
	}

	if previous.ID != ProtocolVersions.MINECRAFT_1_21_5.ID {
		t.Errorf("expected 1.21.5 below 1.21.6, got %d", previous.ID)
	}

	previous, ok = PreviousProtocolVersion(ProtocolVersions.MINECRAFT_1_21_5)
	if !ok {
		t.Fatal("expected a version below 1.21.5")
	}

	if previous.ID != ProtocolVersions.MINECRAFT_1_21_4.ID {
		t.Errorf("expected 1.21.4 below 1.21.5, got %d", previous.ID)
	}

	previous, ok = PreviousProtocolVersion(ProtocolVersions.MINECRAFT_1_21_4)
	if !ok {
		t.Fatal("expected a version below 1.21.4")
	}

	if previous.ID != ProtocolVersions.MINECRAFT_1_21_2.ID {
		t.Errorf("expected 1.21.2 below 1.21.4, got %d", previous.ID)
	}

	previous, ok = PreviousProtocolVersion(ProtocolVersions.MINECRAFT_1_21_2)
	if !ok {
		t.Fatal("expected a version below 1.21.2")
	}

	if previous.ID != ProtocolVersions.MINECRAFT_1_21.ID {
		t.Errorf("expected 1.21 below 1.21.2, got %d", previous.ID)
	}

	previous, ok = PreviousProtocolVersion(ProtocolVersions.MINECRAFT_1_21)
	if !ok {
		t.Fatal("expected a version below 1.21")
	}

	if previous.ID != ProtocolVersions.MINECRAFT_1_20_5.ID {
		t.Errorf("expected 1.20.5 below 1.21, got %d", previous.ID)
	}

	previous, ok = PreviousProtocolVersion(ProtocolVersions.MINECRAFT_1_20_5)
	if !ok {
		t.Fatal("expected a version below 1.20.5")
	}

	if previous.ID != ProtocolVersions.MINECRAFT_1_20_3.ID {
		t.Errorf("expected 1.20.3 below 1.20.5, got %d", previous.ID)
	}

	previous, ok = PreviousProtocolVersion(ProtocolVersions.MINECRAFT_1_20_3)
	if !ok {
		t.Fatal("expected a version below 1.20.3")
	}

	if previous.ID != ProtocolVersions.MINECRAFT_1_20_2.ID {
		t.Errorf("expected 1.20.2 below 1.20.3, got %d", previous.ID)
	}

	previous, ok = PreviousProtocolVersion(ProtocolVersions.MINECRAFT_1_20_2)
	if !ok {
		t.Fatal("expected a version below 1.20.2")
	}

	if previous.ID != ProtocolVersions.MINECRAFT_1_20.ID {
		t.Errorf("expected 1.20 below 1.20.2, got %d", previous.ID)
	}

	previous, ok = PreviousProtocolVersion(ProtocolVersions.MINECRAFT_1_20)
	if !ok {
		t.Fatal("expected a version below 1.20")
	}

	if previous.ID != ProtocolVersions.MINECRAFT_1_19_4.ID {
		t.Errorf("expected 1.19.4 below 1.20, got %d", previous.ID)
	}

	previous, ok = PreviousProtocolVersion(ProtocolVersions.MINECRAFT_1_19_4)
	if !ok {
		t.Fatal("expected a version below 1.19.4")
	}

	if previous.ID != ProtocolVersions.MINECRAFT_1_19_3.ID {
		t.Errorf("expected 1.19.3 below 1.19.4, got %d", previous.ID)
	}

	previous, ok = PreviousProtocolVersion(ProtocolVersions.MINECRAFT_1_19_3)
	if !ok {
		t.Fatal("expected a version below 1.19.3")
	}

	if previous.ID != ProtocolVersions.MINECRAFT_1_19_1.ID {
		t.Errorf("expected 1.19.1 below 1.19.3, got %d", previous.ID)
	}

	previous, ok = PreviousProtocolVersion(ProtocolVersions.MINECRAFT_1_19_1)
	if !ok {
		t.Fatal("expected a version below 1.19.1")
	}

	if previous.ID != ProtocolVersions.MINECRAFT_1_19.ID {
		t.Errorf("expected 1.19 below 1.19.1, got %d", previous.ID)
	}

	previous, ok = PreviousProtocolVersion(ProtocolVersions.MINECRAFT_1_19)
	if !ok {
		t.Fatal("expected a version below 1.19")
	}

	if previous.ID != ProtocolVersions.MINECRAFT_1_18_2.ID {
		t.Errorf("expected 1.18.2 below 1.19, got %d", previous.ID)
	}

	previous, ok = PreviousProtocolVersion(ProtocolVersions.MINECRAFT_1_18_2)
	if !ok {
		t.Fatal("expected a version below 1.18.2")
	}

	if previous.ID != ProtocolVersions.MINECRAFT_1_18.ID {
		t.Errorf("expected 1.18 below 1.18.2, got %d", previous.ID)
	}

	previous, ok = PreviousProtocolVersion(ProtocolVersions.MINECRAFT_1_18)
	if !ok {
		t.Fatal("expected a version below 1.18")
	}

	if previous.ID != ProtocolVersions.MINECRAFT_1_17_1.ID {
		t.Errorf("expected 1.17.1 below 1.18, got %d", previous.ID)
	}

	if _, ok := PreviousProtocolVersion(SupportedProtocolVersions[0]); ok {
		t.Error("expected nothing below the oldest version")
	}

	if _, ok := PreviousProtocolVersion(ProtocolVersions.ZERO); ok {
		t.Error("expected nothing below a version that is not on the chain")
	}
}

func TestIsSupportedProtocolVersion(t *testing.T) {
	for _, version := range SupportedProtocolVersions {
		if !IsSupportedProtocolVersion(version) {
			t.Errorf("protocol %d is on the chain and should be supported", version.ID)
		}
	}

	// ZERO is what a connection speaks before its handshake, which is not a
	// version anything is carried to or from.
	if IsSupportedProtocolVersion(ProtocolVersions.ZERO) {
		t.Error("expected the zero version not to be supported")
	}
}

// 1.20.2 is where the configuration phase appeared: every version from it on
// passes through the phase, and the thirty-eight versions below it go from their
// login straight into play.
func TestHasConfigurationPhase(t *testing.T) {
	for _, version := range SupportedProtocolVersions[:38] {
		if version.HasConfigurationPhase() {
			t.Errorf("protocol %d has a configuration phase, want the login to lead straight into play", version.ID)
		}
	}

	if ProtocolVersions.MINECRAFT_1_20.HasConfigurationPhase() {
		t.Error("1.20 has a configuration phase, want the login to lead straight into play")
	}

	if ProtocolVersions.MINECRAFT_1_19_4.HasConfigurationPhase() {
		t.Error("1.19.4 has a configuration phase, want the login to lead straight into play")
	}

	if ProtocolVersions.MINECRAFT_1_19_3.HasConfigurationPhase() {
		t.Error("1.19.3 has a configuration phase, want the login to lead straight into play")
	}

	if ProtocolVersions.MINECRAFT_1_19_1.HasConfigurationPhase() {
		t.Error("1.19.1 has a configuration phase, want the login to lead straight into play")
	}

	if ProtocolVersions.MINECRAFT_1_19.HasConfigurationPhase() {
		t.Error("1.19 has a configuration phase, want the login to lead straight into play")
	}

	if ProtocolVersions.MINECRAFT_1_18_2.HasConfigurationPhase() {
		t.Error("1.18.2 has a configuration phase, want the login to lead straight into play")
	}

	if ProtocolVersions.MINECRAFT_1_18.HasConfigurationPhase() {
		t.Error("1.18 has a configuration phase, want the login to lead straight into play")
	}

	if ProtocolVersions.MINECRAFT_1_17_1.HasConfigurationPhase() {
		t.Error("1.17.1 has a configuration phase, want the login to lead straight into play")
	}

	for _, version := range SupportedProtocolVersions[38:] {
		if !version.HasConfigurationPhase() {
			t.Errorf("protocol %d has no configuration phase, want one on every version from 1.20.2", version.ID)
		}
	}

	if !ProtocolVersions.MINECRAFT_1_20_2.HasConfigurationPhase() {
		t.Error("1.20.2 has no configuration phase, which is the version that introduced it")
	}
}

// 1.13 is where the login plugin messages appeared: 1.12.2, 1.12.1, 1.12,
// 1.11.1, 1.11, 1.10, 1.9.3, 1.9.2, 1.9.1, 1.9, 1.8, 1.7.6 and 1.7.2 below it have none, and every version
// from it on answers a request.
func TestHasLoginPluginMessages(t *testing.T) {
	if ProtocolVersions.MINECRAFT_1_8.HasLoginPluginMessages() {
		t.Error("1.8 has login plugin messages, want a client that has no packet for them")
	}

	if ProtocolVersions.MINECRAFT_1_9.HasLoginPluginMessages() {
		t.Error("1.9 has login plugin messages, want a client that has no packet for them")
	}

	if ProtocolVersions.MINECRAFT_1_9_1.HasLoginPluginMessages() {
		t.Error("1.9.1 has login plugin messages, want a client that has no packet for them")
	}

	if ProtocolVersions.MINECRAFT_1_9_2.HasLoginPluginMessages() {
		t.Error("1.9.2 has login plugin messages, want a client that has no packet for them")
	}

	if ProtocolVersions.MINECRAFT_1_9_3.HasLoginPluginMessages() {
		t.Error("1.9.3 has login plugin messages, want a client that has no packet for them")
	}

	if ProtocolVersions.MINECRAFT_1_10.HasLoginPluginMessages() {
		t.Error("1.10 has login plugin messages, want a client that has no packet for them")
	}

	if ProtocolVersions.MINECRAFT_1_11.HasLoginPluginMessages() {
		t.Error("1.11 has login plugin messages, want a client that has no packet for them")
	}

	if ProtocolVersions.MINECRAFT_1_11_1.HasLoginPluginMessages() {
		t.Error("1.11.1 has login plugin messages, want a client that has no packet for them")
	}

	if ProtocolVersions.MINECRAFT_1_12.HasLoginPluginMessages() {
		t.Error("1.12 has login plugin messages, want a client that has no packet for them")
	}

	if ProtocolVersions.MINECRAFT_1_12_1.HasLoginPluginMessages() {
		t.Error("1.12.1 has login plugin messages, want a client that has no packet for them")
	}

	if ProtocolVersions.MINECRAFT_1_12_2.HasLoginPluginMessages() {
		t.Error("1.12.2 has login plugin messages, want a client that has no packet for them")
	}

	for _, version := range SupportedProtocolVersions[13:] {
		if !version.HasLoginPluginMessages() {
			t.Errorf("protocol %d has no login plugin messages, want them on every version from 1.13", version.ID)
		}
	}
}

// 1.19.3 is where the profile key left the login, and with it the client's
// way of signing the encryption challenge: the two versions below it may
// sign, since 1.19 is where the key appeared, and every version from it on
// encrypts, as do 1.18.2, 1.18 and 1.17.1 below the two, from before there
// was a key.
func TestMaySignEncryptionChallenge(t *testing.T) {
	if ProtocolVersions.MINECRAFT_1_17_1.MaySignEncryptionChallenge() {
		t.Error("1.17.1 may sign the encryption challenge, want a client from before the profile key to encrypt it")
	}

	if ProtocolVersions.MINECRAFT_1_18.MaySignEncryptionChallenge() {
		t.Error("1.18 may sign the encryption challenge, want a client from before the profile key to encrypt it")
	}

	if ProtocolVersions.MINECRAFT_1_18_2.MaySignEncryptionChallenge() {
		t.Error("1.18.2 may sign the encryption challenge, want a client from before the profile key to encrypt it")
	}

	if !ProtocolVersions.MINECRAFT_1_19.MaySignEncryptionChallenge() {
		t.Error("1.19 may not sign the encryption challenge, want a client with a profile key allowed to")
	}

	if !ProtocolVersions.MINECRAFT_1_19_1.MaySignEncryptionChallenge() {
		t.Error("1.19.1 may not sign the encryption challenge, want a client with a profile key allowed to")
	}

	for _, version := range SupportedProtocolVersions[35:] {
		if version.MaySignEncryptionChallenge() {
			t.Errorf("protocol %d may sign the encryption challenge, want every version from 1.19.3 to encrypt it", version.ID)
		}
	}

	if ProtocolVersions.ZERO.MaySignEncryptionChallenge() {
		t.Error("protocol zero may sign the encryption challenge, want a connection with no version yet to be able to do nothing")
	}
}

// 26.4 is where the three things below began, and every version this server
// speaks is on one side of it or the other: a login encrypted by a key
// exchange, compression that starts with the login success, and a debug
// screen that cannot do without the server's brand.
func TestWhat26_4BeganStartsAt26_4(t *testing.T) {
	gates := map[string]func(ProtocolVersion) bool{
		"exchanges session keys": ProtocolVersion.ExchangesSessionKeys,
		"defers compression":     ProtocolVersion.DefersCompression,
		"expects a server brand": ProtocolVersion.ExpectsServerBrand,
	}

	for name, gate := range gates {
		for _, version := range SupportedProtocolVersions {
			want := version.ID >= ProtocolVersions.MINECRAFT_26_4.ID

			if got := gate(version); got != want {
				t.Errorf("protocol %d %s = %t, want %t", version.ID, name, got, want)
			}
		}

		if !gate(ProtocolVersions.MINECRAFT_26_4) {
			t.Errorf("26.4 %s = false, want the version it began at to do it", name)
		}

		if gate(ProtocolVersions.MINECRAFT_26_3) {
			t.Errorf("26.3 %s = true, want the last version before it left alone", name)
		}

		if gate(ProtocolVersions.ZERO) {
			t.Errorf("protocol zero %s = true, want a connection with no version yet to be asked for nothing new", name)
		}
	}

	if LatestProtocolVersion.ID != ProtocolVersions.MINECRAFT_26_4.ID {
		t.Errorf("the latest version is %d, want 26.4's %d", LatestProtocolVersion.ID, ProtocolVersions.MINECRAFT_26_4.ID)
	}
}
