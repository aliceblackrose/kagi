package jsonfile

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/aliceblackrose/kagi"
)

func TestPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "permissions.json")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SetUser("discord", "u", kagi.Grant{Node: "app.*", Effect: kagi.Allow}); err != nil {
		t.Fatal(err)
	}
	if err := s.SetRole("discord", "g", "r", kagi.Grant{Node: "app.ban", Effect: kagi.Deny}); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	subject := kagi.Subject{ID: "u", Roles: []string{"r"}}
	scope := kagi.Scope{Platform: "discord", GuildID: "g"}
	e := kagi.New(s)
	if ok, err := e.Has(ctx, subject, scope, "app.read"); !ok || err != nil {
		t.Fatalf("restored user = %t, %v", ok, err)
	}
	if ok, err := e.Has(ctx, subject, scope, "app.ban"); ok || err != nil {
		t.Fatalf("restored role = %t, %v", ok, err)
	}
	if err := s.SetUser("discord", "u", kagi.Grant{Node: "app.read", Effect: kagi.Unset}); !errors.Is(err, kagi.ErrInvalidGrant) {
		t.Fatalf("invalid update = %v", err)
	}
	if ok, err := e.Has(ctx, subject, scope, "app.read"); !ok || err != nil {
		t.Fatalf("snapshot lost = %t, %v", ok, err)
	}
	if err := s.SetUser("discord", "u"); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if ok, err := kagi.New(s).Has(ctx, subject, scope, "app.read"); ok || err != nil {
		t.Fatalf("deleted assignment = %t, %v", ok, err)
	}
}

func TestCorruptFile(t *testing.T) {
	for _, raw := range []string{
		"{", "{}", "null", "{\"version\":2}",
		"{\"version\":1,\"extra\":true}",
		"{\"version\":1} {}",
		"{\"version\":1,\"assignments\":[{\"platform\":\"discord\",\"id\":\"u\",\"grants\":[]}]}",
	} {
		path := filepath.Join(t.TempDir(), "permissions.json")
		if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := Open(path); !errors.Is(err, ErrInvalidFile) {
			t.Errorf("Open(%q) = %v", raw, err)
		}
		data, err := os.ReadFile(path)
		if err != nil || string(data) != raw {
			t.Fatalf("corrupt file modified: %s, %v", data, err)
		}
	}
}

func TestWriteFailurePreservesSnapshot(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "state")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "permissions.json")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SetUser("discord", "u", kagi.Grant{Node: "app.read", Effect: kagi.Allow}); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	if err := s.SetUser("discord", "u"); err == nil {
		t.Fatal("expected write failure")
	}
	ok, err := kagi.New(s).Has(context.Background(), kagi.Subject{ID: "u"}, kagi.Scope{Platform: "discord"}, "app.read")
	if !ok || err != nil {
		t.Fatalf("failed update published: %t, %v", ok, err)
	}
}
