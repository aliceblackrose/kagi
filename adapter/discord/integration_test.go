package discord

import (
	"context"
	"testing"

	"github.com/aliceblackrose/kagi"
)

func TestAuthorizeDiscord(t *testing.T) {
	a := NewAuthorizer(kagi.New(kagi.ProviderFunc(func(context.Context, kagi.Subject, kagi.Scope) ([]kagi.Grant, error) {
		return []kagi.Grant{{Node: "app.read", Effect: kagi.Allow}}, nil
	})))
	mask := uint64(1 << 2)
	ctx := context.Background()
	if ok, err := a.AuthorizeDiscord(ctx, "u", "g", "c", nil, &mask, []string{"app.read", string(BanMembers)}); !ok || err != nil {
		t.Fatalf("mixed check = %t, %v", ok, err)
	}
	if ok, err := a.AuthorizeDiscord(ctx, "u", "", "dm", nil, nil, []string{"app.read"}); !ok || err != nil {
		t.Fatalf("DM app check = %t, %v", ok, err)
	}
	if ok, err := a.AuthorizeDiscord(ctx, "u", "", "dm", nil, nil, []string{string(BanMembers)}); ok || err != nil {
		t.Fatalf("DM native check = %t, %v", ok, err)
	}
}
