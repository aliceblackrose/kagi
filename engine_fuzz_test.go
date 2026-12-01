package kagi

import (
	"context"
	"testing"
)

func FuzzAuthorizationBoundary(f *testing.F) {
	f.Add("discord.member.ban", "discord.*")
	f.Add("app.read", "*")
	f.Add("app.read", "app.*")
	f.Fuzz(func(t *testing.T, raw, pattern string) {
		node, grant := Node(raw), Node(pattern)
		e := New(source(Grant{Node: grant, Effect: Allow}))
		d, err := e.Check(context.Background(), Subject{ID: "u"}, Scope{Platform: "discord"}, node)
		if err != nil {
			if d.Allowed {
				t.Fatal("error allowed a request")
			}
			return
		}
		if d.Reason == ReservedNode && d.Allowed {
			t.Fatal("application grant crossed the native boundary")
		}
		if d.Allowed && !grant.Match(node) {
			t.Fatal("allowed without a matching grant")
		}
	})
}

func BenchmarkCheckAll(b *testing.B) {
	e := New(source(
		Grant{Node: "app.*", Effect: Allow},
		Grant{Node: "app.admin", Effect: Deny},
		Grant{Node: "app.history.*", Effect: Allow},
	))
	ctx := context.Background()
	subject := Subject{ID: "u"}
	scope := Scope{Platform: "discord", GuildID: "g", ChannelID: "c"}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := e.CheckAll(ctx, subject, scope, "app.read", "app.admin", "app.history.view"); err != nil {
			b.Fatal(err)
		}
	}
}
