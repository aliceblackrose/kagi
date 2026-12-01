package discord_test

import (
	"fmt"

	"github.com/aliceblackrose/kagi/adapter/discord"
)

func ExampleDecode() {
	nodes, unknown := discord.Decode(2054)
	fmt.Println(nodes)
	fmt.Println(unknown)
	// Output:
	// [discord.member.kick discord.member.ban discord.message.send]
	// 0
}
