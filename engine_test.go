package kagi

import (
	"context"
	"errors"
	"testing"
)

func source(grants ...Grant) Provider {
	return ProviderFunc(func(context.Context, Subject, Scope) ([]Grant, error) {
		return grants, nil
	})
}

func TestPrecedence(t *testing.T) {
	global := Scope{}
	guild := Scope{Platform: "discord", GuildID: "g"}
	channel := Scope{Platform: "discord", GuildID: "g", ChannelID: "c"}
	allow := Grant{"moderation.*", Allow, global}
	deny := Grant{"moderation.ban", Deny, global}
	tests := []struct {
		name   string
		grants []Grant
		want   Effect
	}{
		{"default deny", nil, Unset},
		{"wildcard", []Grant{allow}, Allow},
		{"exact deny", []Grant{deny, allow}, Deny},
		{"scope beats exact", []Grant{deny, {"moderation.*", Allow, guild}}, Allow},
		{"channel beats guild", []Grant{{"*", Deny, channel}, {"moderation.ban", Allow, guild}}, Deny},
		{"longer wildcard", []Grant{{"*", Deny, global}, allow}, Allow},
		{"deny tie", []Grant{{"moderation.ban", Allow, global}, deny}, Deny},
		{"other guild ignored", []Grant{allow, {"moderation.ban", Deny, Scope{Platform: "discord", GuildID: "other"}}}, Allow},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for i := 0; i < 2; i++ {
				e := New(source(tt.grants...))
				d, err := e.Check(context.Background(), Subject{ID: "u"}, channel, "moderation.ban")
				if err != nil || d.Effect != tt.want || d.Allowed != (tt.want == Allow) {
					t.Fatalf("decision = %+v, %v", d, err)
				}
				if (d.Matched == nil) != (tt.want == Unset) {
					t.Fatalf("unexpected match: %+v", d)
				}
				for left, right := 0, len(tt.grants)-1; left < right; left, right = left+1, right-1 {
					tt.grants[left], tt.grants[right] = tt.grants[right], tt.grants[left]
				}
			}
		})
	}
}

func TestBatchAndNativeBoundary(t *testing.T) {
	calls := 0
	p := ProviderFunc(func(context.Context, Subject, Scope) ([]Grant, error) {
		calls++
		return []Grant{{"*", Allow, Scope{}}, {"discord.member.ban", Allow, Scope{}}}, nil
	})
	e := New(p)
	ctx := context.Background()
	subject := Subject{ID: "u"}
	scope := Scope{Platform: "discord"}
	d, err := e.CheckAll(ctx, subject, scope, "app.read", "discord.member.ban", "discord", "app.write")
	if err != nil || len(d) != 4 || !d[0].Allowed || d[1].Allowed || d[2].Allowed || !d[3].Allowed || d[1].Reason != ReservedNode || calls != 1 {
		t.Fatalf("batch = %+v, %v; calls %d", d, err, calls)
	}
	if ok, err := e.HasAll(ctx, subject, scope, "app.read", "discord.member.ban"); ok || err != nil {
		t.Fatalf("HasAll = %t, %v", ok, err)
	}
	if ok, err := e.HasAny(ctx, subject, scope, "app.read", "discord.member.ban"); !ok || err != nil {
		t.Fatalf("HasAny = %t, %v", ok, err)
	}
	if ok, err := e.HasAll(ctx, subject, scope); !ok || err != nil {
		t.Fatalf("empty HasAll = %t, %v", ok, err)
	}
	if ok, err := e.HasAny(ctx, subject, scope); ok || err != nil {
		t.Fatalf("empty HasAny = %t, %v", ok, err)
	}
}

func TestFailClosed(t *testing.T) {
	ctx := context.Background()
	subject := Subject{ID: "u"}
	scope := Scope{Platform: "discord"}
	failure := errors.New("offline")
	bad := ProviderFunc(func(context.Context, Subject, Scope) ([]Grant, error) { return nil, failure })
	for _, tt := range []struct {
		engine *Engine
		want   error
	}{
		{New(source(Grant{"*", Allow, Scope{}}), bad), failure},
		{New(source(Grant{"*", Unset, Scope{}})), ErrInvalidGrant},
		{New(nil), ErrInvalidProvider},
	} {
		if ok, err := tt.engine.HasAny(ctx, subject, scope, "app.read"); ok || !errors.Is(err, tt.want) {
			t.Fatalf("fail closed = %t, %v; want %v", ok, err, tt.want)
		}
	}
	e := New(source(Grant{"*", Allow, Scope{}}))
	if _, err := e.Check(ctx, subject, scope, "*"); !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("wildcard request = %v", err)
	}
	if _, err := e.Check(ctx, Subject{}, scope, "app.read"); !errors.Is(err, ErrInvalidSubject) {
		t.Fatalf("empty subject = %v", err)
	}
	if _, err := e.Check(ctx, subject, Scope{ChannelID: "c"}, "app.read"); !errors.Is(err, ErrInvalidScope) {
		t.Fatalf("bad scope = %v", err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if ok, err := e.Has(cancelled, subject, scope, "app.read"); ok || !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation = %t, %v", ok, err)
	}
}

func TestDecisionAndProviderIsolation(t *testing.T) {
	s := Subject{ID: "u", Roles: []string{"r"}}
	scope := Scope{Platform: "discord", GuildID: "g"}
	mutate := ProviderFunc(func(_ context.Context, subject Subject, _ Scope) ([]Grant, error) {
		subject.Roles[0] = "mutated"
		return []Grant{{"app.read", Allow, Scope{}}}, nil
	})
	verify := ProviderFunc(func(_ context.Context, subject Subject, _ Scope) ([]Grant, error) {
		if subject.Roles[0] != "r" {
			t.Fatal("provider mutated another provider's subject")
		}
		return []Grant{{"app.read", Deny, Scope{}}}, nil
	})
	d, err := New(mutate, verify).Check(context.Background(), s, scope, "app.read")
	if err != nil || d.Allowed || d.ProviderIndex != 1 || d.Matched == nil || d.Matched.Effect != Deny || s.Roles[0] != "r" {
		t.Fatalf("decision = %+v, %v", d, err)
	}
}
