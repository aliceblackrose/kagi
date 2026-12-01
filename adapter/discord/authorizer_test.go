package discord

import (
	"context"
	"errors"
	"testing"

	"github.com/aliceblackrose/kagi"
)

func request(t *testing.T, mask uint64) Request {
	t.Helper()
	scope := kagi.Scope{Platform: "discord", GuildID: "g", ChannelID: "c"}
	evidence, err := NewEffectivePermissions("u", scope, mask)
	if err != nil {
		t.Fatal(err)
	}
	return Request{Subject: kagi.Subject{ID: "u"}, Scope: scope, Native: &evidence}
}

func TestMixedAuthorization(t *testing.T) {
	ctx := context.Background()
	calls := 0
	engine := kagi.New(kagi.ProviderFunc(func(context.Context, kagi.Subject, kagi.Scope) ([]kagi.Grant, error) {
		calls++
		return []kagi.Grant{
			{Node: "*", Effect: kagi.Allow},
			{Node: "moderation.ban", Effect: kagi.Deny},
			{Node: BanMembers, Effect: kagi.Allow},
			{Node: KickMembers, Effect: kagi.Deny},
		}, nil
	}))
	a := NewAuthorizer(engine)
	req := request(t, 1<<1 | 1<<3 | 1<<63)
	nodes := []kagi.Node{KickMembers, BanMembers, Administrator, "moderation.kick", "moderation.ban", "discord.future_flag"}
	ds, err := a.CheckAll(ctx, req, nodes...)
	if err != nil || len(ds) != len(nodes) || calls != 1 {
		t.Fatalf("batch = %+v, %v, calls %d", ds, err, calls)
	}
	want := []bool{true, false, true, true, false, false}
	reasons := []kagi.Reason{NativeAllowed, NativeDenied, NativeAllowed, kagi.MatchedGrant, kagi.MatchedGrant, NativeUnknown}
	for i, d := range ds {
		if d.Node != nodes[i] || d.Allowed != want[i] || d.Reason != reasons[i] {
			t.Errorf("decision %d = %+v", i, d)
		}
	}
	if ds[0].Matched != nil || ds[0].ProviderIndex != -1 || ds[0].Effect != kagi.Allow || ds[1].Effect != kagi.Deny || ds[5].Effect != kagi.Unset {
		t.Fatalf("native decision metadata incorrect: %+v", ds)
	}
	if ok, err := a.HasAll(ctx, req, KickMembers, "moderation.kick"); !ok || err != nil {
		t.Fatalf("HasAll = %t, %v", ok, err)
	}
	if ok, err := a.HasAll(ctx, req, KickMembers, "moderation.ban"); ok || err != nil {
		t.Fatalf("HasAll = %t, %v", ok, err)
	}
	if ok, err := a.HasAny(ctx, req, BanMembers, "moderation.kick"); !ok || err != nil {
		t.Fatalf("HasAny = %t, %v", ok, err)
	}
	if ok, err := a.HasAny(ctx, req, BanMembers, "moderation.ban"); ok || err != nil {
		t.Fatalf("HasAny = %t, %v", ok, err)
	}
}

func TestMissingAndBoundEvidence(t *testing.T) {
	ctx := context.Background()
	var a Authorizer
	req := request(t, 0)
	d, err := a.Check(ctx, req, BanMembers)
	if err != nil || d.Allowed || d.Effect != kagi.Deny || d.Reason != NativeDenied {
		t.Fatalf("zero mask = %+v, %v", d, err)
	}
	req.Native = nil
	d, err = a.Check(ctx, req, BanMembers)
	if err != nil || d.Allowed || d.Effect != kagi.Unset || d.Reason != NativeUnavailable {
		t.Fatalf("missing mask = %+v, %v", d, err)
	}
	req = request(t, 1<<2)
	req.Subject.ID = "other"
	if ok, err := a.Has(ctx, req, BanMembers); ok || !errors.Is(err, ErrEvidenceMismatch) {
		t.Fatalf("foreign subject = %t, %v", ok, err)
	}
	req = request(t, 1<<2)
	req.Scope.ChannelID = "other"
	if ok, err := a.Has(ctx, req, BanMembers); ok || !errors.Is(err, ErrEvidenceMismatch) {
		t.Fatalf("foreign channel = %t, %v", ok, err)
	}
	req = request(t, 1<<2)
	req.Scope.GuildID = "other"
	if ok, err := a.Has(ctx, req, BanMembers); ok || !errors.Is(err, ErrEvidenceMismatch) {
		t.Fatalf("foreign guild = %t, %v", ok, err)
	}
	req = request(t, 1<<2)
	req.Native = &EffectivePermissions{}
	if _, err := a.Check(ctx, req, BanMembers); !errors.Is(err, ErrEvidenceMismatch) {
		t.Fatalf("zero evidence = %v", err)
	}
	dm := Request{Subject: kagi.Subject{ID: "u"}, Scope: kagi.Scope{Platform: "discord"}}
	if _, err := NewEffectivePermissions("u", dm.Scope, 1<<2); !errors.Is(err, kagi.ErrInvalidScope) {
		t.Fatalf("DM native evidence = %v", err)
	}
	if d, err := a.Check(ctx, dm, BanMembers); err != nil || d.Reason != NativeUnavailable {
		t.Fatalf("DM check = %+v, %v", d, err)
	}
}

func TestFailClosedAndNativeOnly(t *testing.T) {
	ctx := context.Background()
	req := request(t, 1<<2)
	failure := errors.New("provider offline")
	a := NewAuthorizer(kagi.New(kagi.ProviderFunc(func(context.Context, kagi.Subject, kagi.Scope) ([]kagi.Grant, error) {
		return nil, failure
	})))
	if ok, err := a.HasAny(ctx, req, BanMembers, "app.read"); ok || !errors.Is(err, failure) {
		t.Fatalf("mixed provider error = %t, %v", ok, err)
	}
	if ok, err := a.Has(ctx, req, BanMembers); !ok || err != nil {
		t.Fatalf("native-only check = %t, %v", ok, err)
	}
	if ok, err := a.Has(ctx, req, "discord.*"); ok || !errors.Is(err, kagi.ErrInvalidRequest) {
		t.Fatalf("wildcard request = %t, %v", ok, err)
	}
	if ok, err := a.HasAll(ctx, req); !ok || err != nil {
		t.Fatalf("empty all = %t, %v", ok, err)
	}
	if ok, err := a.HasAny(ctx, req); ok || err != nil {
		t.Fatalf("empty any = %t, %v", ok, err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if ok, err := a.Has(cancelled, req, BanMembers); ok || !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled check = %t, %v", ok, err)
	}
	req.Scope.Platform = "other"
	req.Native = nil
	if _, err := a.Check(ctx, req, BanMembers); !errors.Is(err, kagi.ErrInvalidScope) {
		t.Fatalf("non-Discord scope = %v", err)
	}
}

func TestAdministratorDoesNotAuthorizeApplication(t *testing.T) {
	var a Authorizer
	req := request(t, KnownMask())
	if ok, err := a.Has(context.Background(), req, "app.admin"); ok || err != nil {
		t.Fatalf("admin application check = %t, %v", ok, err)
	}
}
