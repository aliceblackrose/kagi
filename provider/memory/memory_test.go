package memory

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/aliceblackrose/kagi"
)

func TestAssignments(t *testing.T) {
	var store Store
	ctx := context.Background()
	subject := kagi.Subject{ID: "u", Roles: []string{"r", "r"}}
	scope := kagi.Scope{Platform: "discord", GuildID: "g"}
	grants := []kagi.Grant{{Node: "app.*", Effect: kagi.Allow}}
	if err := store.SetUser("discord", "u", grants...); err != nil {
		t.Fatal(err)
	}
	grants[0].Effect = kagi.Deny
	if err := store.SetRole("discord", "g", "r", kagi.Grant{Node: "app.ban", Effect: kagi.Deny}); err != nil {
		t.Fatal(err)
	}
	e := kagi.New(&store)
	for _, tt := range []struct {
		scope kagi.Scope
		node  kagi.Node
		want  bool
	}{
		{scope, "app.read", true},
		{scope, "app.ban", false},
		{kagi.Scope{Platform: "discord", GuildID: "other"}, "app.ban", true},
		{kagi.Scope{Platform: "other", GuildID: "g"}, "app.read", false},
	} {
		if got, err := e.Has(ctx, subject, tt.scope, tt.node); got != tt.want || err != nil {
			t.Fatalf("Has(%+v, %q) = %t, %v", tt.scope, tt.node, got, err)
		}
	}
	resolved, err := store.Resolve(ctx, subject, scope)
	if err != nil || len(resolved) != 2 {
		t.Fatalf("Resolve = %+v, %v", resolved, err)
	}
	resolved[0].Effect = kagi.Deny
	if err := store.SetUser("discord", "u", kagi.Grant{Node: "app.read", Effect: kagi.Unset}); !errors.Is(err, kagi.ErrInvalidGrant) {
		t.Fatalf("invalid update = %v", err)
	}
	if ok, err := e.Has(ctx, subject, scope, "app.read"); !ok || err != nil {
		t.Fatalf("previous snapshot lost: %t, %v", ok, err)
	}
	if err := store.SetUser("discord", "u"); err != nil {
		t.Fatal(err)
	}
	if ok, err := e.Has(ctx, subject, scope, "app.read"); ok || err != nil {
		t.Fatalf("deleted user grant: %t, %v", ok, err)
	}
}

func TestRoleScope(t *testing.T) {
	s := New()
	bad := kagi.Grant{Node: "app.read", Effect: kagi.Allow, Scope: kagi.Scope{Platform: "discord", GuildID: "other"}}
	if err := s.SetRole("discord", "g", "r", bad); !errors.Is(err, kagi.ErrInvalidGrant) {
		t.Fatalf("foreign role scope = %v", err)
	}
}

func TestConcurrent(t *testing.T) {
	s := New()
	e := kagi.New(s)
	scope := kagi.Scope{Platform: "discord"}
	subject := kagi.Subject{ID: "u"}
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				if err := s.SetUser("discord", "u", kagi.Grant{Node: "app.read", Effect: kagi.Allow}); err != nil {
					t.Error(err)
				}
				if ok, err := e.Has(context.Background(), subject, scope, "app.read"); !ok || err != nil {
					t.Errorf("concurrent check = %t, %v", ok, err)
				}
			}
		}()
	}
	wg.Wait()
}
