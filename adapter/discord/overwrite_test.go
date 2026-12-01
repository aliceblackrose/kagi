package discord

import (
	"errors"
	"slices"
	"testing"

	"github.com/aliceblackrose/kagi"
)

func TestNamedOverwrite(t *testing.T) {
	allow := MustPermissions(ViewChannel, SendMessages)
	deny := MustPermissions(ManageMessages)
	o, err := NewOverwrite(allow, deny)
	if err != nil {
		t.Fatal(err)
	}
	a, d, err := o.DiscordGo()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := OverwriteFromDiscordGo(a, d)
	if err != nil || restored != o || !restored.Allowed().Has(SendMessages) || !restored.Denied().Has(ManageMessages) {
		t.Fatalf("overwrite round trip: %+v, %v", restored, err)
	}
	if _, err := NewOverwrite(allow, allow); !errors.Is(err, ErrConflictingOverwrite) {
		t.Fatal("overlapping flags accepted")
	}
}

func TestPermissionNames(t *testing.T) {
	names := []string{BanMembers, SendMessages}
	p, err := PermissionsFromNames(names...)
	if err != nil || !slices.Equal(p.Names(), names) {
		t.Fatalf("names round trip: %v, %v", p.Names(), err)
	}
	// Both untyped string and typed node APIs accept native constants.
	var name string = BanMembers
	var node kagi.Node = BanMembers
	if name != string(node) || !p.Has(node) {
		t.Fatal("named constant incompatible")
	}
	scope := kagi.Scope{Platform: "discord", GuildID: "g"}
	mask, err := p.DiscordGo()
	if err != nil {
		t.Fatal(err)
	}
	evidence, err := NewEffectivePermissionsFromDiscordGo("u", scope, mask)
	if err != nil || evidence.mask != p.Mask() {
		t.Fatalf("effective snapshot: %+v, %v", evidence, err)
	}
}
