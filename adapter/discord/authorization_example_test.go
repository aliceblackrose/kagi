package discord_test

import (
	"context"
	"fmt"

	"github.com/aliceblackrose/kagi"
	"github.com/aliceblackrose/kagi/adapter/discord"
	"github.com/aliceblackrose/kagi/provider/memory"
)

func ExampleAuthorizer() {
	store := memory.New()
	if err := store.SetUser("discord", "u", kagi.Grant{
		Node: "moderation.ban", Effect: kagi.Allow,
	}); err != nil {
		panic(err)
	}
	scope := kagi.Scope{Platform: "discord", GuildID: "g", ChannelID: "c"}
	// In production this effective mask comes from the trusted interaction.
	native, err := discord.NewEffectivePermissions("u", scope, 1<<2)
	if err != nil {
		panic(err)
	}
	req := discord.Request{Subject: kagi.Subject{ID: "u"}, Scope: scope, Native: &native}
	auth := discord.NewAuthorizer(kagi.New(store))
	ok, err := auth.HasAll(context.Background(), req, discord.BanMembers, "moderation.ban")
	fmt.Println(ok, err)
	// Output:
	// true <nil>
}
