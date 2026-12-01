package discord_test

import (
	"encoding/json"
	"fmt"

	"github.com/aliceblackrose/kagi/adapter/discord"
)

func ExamplePermissions() {
	p := discord.MustPermissions(discord.ViewChannel, discord.SendMessages)
	fmt.Println(p.Has(discord.SendMessages))
	fmt.Println(p.Has(discord.BanMembers))
	fmt.Println(p.Nodes())
	raw, err := json.Marshal(p)
	if err != nil {
		panic(err)
	}
	fmt.Println(string(raw))
	// Output:
	// true
	// false
	// [discord.channel.view discord.message.send]
	// "3072"
}
