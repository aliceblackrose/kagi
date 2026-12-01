package kagi_test

import (
	"context"
	"fmt"

	"github.com/aliceblackrose/kagi"
	"github.com/aliceblackrose/kagi/provider/memory"
)

func ExampleEngine() {
	store := memory.New()
	_ = store.SetUser("discord", "u",
		kagi.Grant{Node: "moderation.*", Effect: kagi.Allow},
		kagi.Grant{Node: "moderation.ban", Effect: kagi.Deny},
	)
	engine := kagi.New(store)
	ctx := context.Background()
	user := kagi.Subject{ID: "u"}
	scope := kagi.Scope{Platform: "discord", GuildID: "g"}
	for _, node := range []kagi.Node{"moderation.kick", "moderation.ban", "discord.member.ban"} {
		d, _ := engine.Check(ctx, user, scope, node)
		fmt.Println(node, d.Allowed, d.Reason)
	}
	// Output:
	// moderation.kick true matched_grant
	// moderation.ban false matched_grant
	// discord.member.ban false reserved_native_namespace
}
