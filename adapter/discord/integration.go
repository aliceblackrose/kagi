package discord

import (
	"context"

	"github.com/aliceblackrose/kagi"
)

// AuthorizeDiscord is a dependency-free bridge for command frameworks.
// permissions must point to a trusted effective member mask, or be nil when
// no native evidence exists. Direct messages use platform-only scope.
func (a Authorizer) AuthorizeDiscord(ctx context.Context, userID, guildID, channelID string, roles []string, permissions *uint64, required []string) (bool, error) {
	scope := kagi.Scope{Platform: "discord", GuildID: guildID}
	if guildID != "" {
		scope.ChannelID = channelID
	}
	req := Request{Subject: kagi.Subject{ID: userID, Roles: roles}, Scope: scope}
	if permissions != nil {
		native, err := NewEffectivePermissions(userID, scope, *permissions)
		if err != nil {
			return false, err
		}
		req.Native = &native
	}
	nodes := make([]kagi.Node, len(required))
	for i, node := range required {
		nodes[i] = kagi.Node(node)
	}
	return a.HasAll(ctx, req, nodes...)
}
