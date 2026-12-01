package jsonfile

import (
	"context"
	"path/filepath"
	"sync"
	"testing"

	"github.com/aliceblackrose/kagi"
)

func TestConcurrentReadersAndWriter(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "permissions.json"))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	e := kagi.New(s)
	subject := kagi.Subject{ID: "u"}
	scope := kagi.Scope{Platform: "discord"}
	replace := func(effect kagi.Effect) error {
		return s.SetUser("discord", "u",
			kagi.Grant{Node: "app.read", Effect: effect},
			kagi.Grant{Node: "app.write", Effect: effect},
		)
	}
	if err := replace(kagi.Allow); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 20; i++ {
			effect := kagi.Allow
			if i%2 == 0 {
				effect = kagi.Deny
			}
			if err := replace(effect); err != nil {
				t.Error(err)
			}
		}
	}()
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				ds, err := e.CheckAll(ctx, subject, scope, "app.read", "app.write")
				if err != nil || len(ds) != 2 || ds[0].Effect != ds[1].Effect {
					t.Errorf("partial snapshot: %+v, %v", ds, err)
				}
			}
		}()
	}
	wg.Wait()
}
