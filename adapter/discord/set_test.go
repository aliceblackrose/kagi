package discord

import (
	"encoding/json"
	"errors"
	"math"
	"net/url"
	"slices"
	"testing"

	"github.com/aliceblackrose/kagi"
)

func TestPermissionSet(t *testing.T) {
	p, err := NewPermissions(BanMembers, KickMembers, SendMessages, BanMembers)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(p.Nodes(), []kagi.Node{KickMembers, BanMembers, SendMessages}) || !p.HasAll(BanMembers, KickMembers) || p.Has(Administrator) || !p.HasAny(Administrator, SendMessages) {
		t.Fatalf("unexpected set: %v", p.Nodes())
	}
	if p.HasAny(SendMessages, "app.read") || p.HasAll("discord.*") || p.HasAny() || !p.HasAll() {
		t.Fatal("invalid or empty permission check")
	}
	q, err := p.With(Administrator)
	if err != nil || !q.Has(Administrator) || p.Has(Administrator) {
		t.Fatal("immutable With failed")
	}
	q, err = q.Without(BanMembers)
	if err != nil || q.Has(BanMembers) || !p.Has(BanMembers) {
		t.Fatal("immutable Without failed")
	}
	if got, err := p.With("app.read"); got != p || !errors.Is(err, ErrUnknownNode) {
		t.Fatal("invalid edit changed set")
	}
	if got, err := p.Without("discord.*"); got != p || !errors.Is(err, ErrUnknownNode) {
		t.Fatal("invalid removal changed set")
	}
	if _, err := NewPermissions("discord.*"); !errors.Is(err, ErrUnknownNode) {
		t.Fatal("wildcard accepted")
	}
	if !p.Union(q).Has(Administrator) || p.Intersection(q).Has(BanMembers) {
		t.Fatal("set operations failed")
	}
}

func TestWireAndDiscordGo(t *testing.T) {
	p := MustPermissions(BanMembers, SendMessages)
	raw, err := json.Marshal(p)
	if err != nil || string(raw) != "\"2052\"" {
		t.Fatalf("JSON = %s, %v", raw, err)
	}
	var restored Permissions
	if err := json.Unmarshal(raw, &restored); err != nil || restored != p {
		t.Fatalf("round trip = %v, %v", restored, err)
	}
	for _, bad := range []string{"null", "2052", "\"\"", "\"-1\"", "\"18446744073709551616\""} {
		if err := json.Unmarshal([]byte(bad), &restored); !errors.Is(err, ErrInvalidMask) || restored != p {
			t.Errorf("invalid JSON %s changed value or returned %v", bad, err)
		}
	}
	mask, err := ToDiscordGo(BanMembers, SendMessages)
	if err != nil {
		t.Fatal(err)
	}
	restored, err = FromDiscordGo(mask)
	if err != nil || restored != p {
		t.Fatalf("DiscordGo round trip: %v, %v", restored, err)
	}
	ptr, err := DefaultMemberPermissions(BanMembers, SendMessages)
	if err != nil || ptr == nil || *ptr != mask {
		t.Fatalf("default = %v, %v", ptr, err)
	}
	ptr, err = DefaultMemberPermissions()
	if err != nil || ptr == nil || *ptr != 0 {
		t.Fatal("empty default lost explicit zero")
	}
	if _, err := FromDiscordGo(-1); !errors.Is(err, ErrInvalidMask) {
		t.Fatal("negative mask accepted")
	}
	p = FromMask(math.MaxUint64)
	if !p.HasUnknown() {
		t.Fatal("unknown bits lost")
	}
	if _, err := p.DiscordGo(); !errors.Is(err, ErrInvalidMask) {
		t.Fatal("overflowing signed conversion accepted")
	}
	edited, err := p.Without(BanMembers)
	if err != nil || edited.Mask() != math.MaxUint64 &^ (1 << 2) || !edited.HasUnknown() {
		t.Fatal("unknown bits lost during edit")
	}
}

func TestInviteURL(t *testing.T) {
	p := MustPermissions(ViewChannel, SendMessages)
	link, err := p.InviteURL("123456789")
	if err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(link)
	if err != nil || u.Host != "discord.com" || u.Query().Get("client_id") != "123456789" || u.Query().Get("permissions") != p.String() || u.Query().Get("scope") != "bot applications.commands" {
		t.Fatalf("invalid invite: %s, %v", link, err)
	}
	if _, err := p.InviteURL("bad&scope=admin"); err == nil {
		t.Fatal("invalid application ID accepted")
	}
}
