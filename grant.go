package kagi

import (
	"errors"
	"fmt"
)

// Effect describes the outcome of a grant. Unset is a decision state, not a
// valid stored grant.
type Effect uint8

const (
	Unset Effect = iota
	Allow
	Deny
)

var (
	ErrInvalidGrant   = errors.New("invalid permission grant")
	ErrInvalidScope   = errors.New("invalid permission scope")
	ErrInvalidSubject = errors.New("invalid permission subject")
	ErrInvalidRequest = errors.New("invalid permission request")
	ErrInvalidProvider = errors.New("invalid permission provider")
)

// Subject identifies the authenticated caller. Role membership must come from
// a trusted source and refer to roles in the requested guild.
type Subject struct {
	ID    string
	Roles []string
}

// Scope is a hierarchical platform/guild/channel context. Empty trailing
// fields are wildcards for grants. Requests must identify a platform.
// Channel scopes require a guild; direct messages use platform scope.
type Scope struct {
	Platform  string
	GuildID   string
	ChannelID string
}

// Validate checks the scope hierarchy. The zero value is a global grant scope.
func (s Scope) Validate() error {
	if (s.Platform == "" && s.GuildID != "") || (s.GuildID == "" && s.ChannelID != "") {
		return ErrInvalidScope
	}
	return nil
}

// Matches reports whether this grant scope contains the requested scope.
func (s Scope) Matches(request Scope) bool {
	return s.Validate() == nil && request.Validate() == nil &&
		(s.Platform == "" || s.Platform == request.Platform) &&
		(s.GuildID == "" || s.GuildID == request.GuildID) &&
		(s.ChannelID == "" || s.ChannelID == request.ChannelID)
}

func (s Scope) specificity() int {
	if s.ChannelID != "" {
		return 3
	}
	if s.GuildID != "" {
		return 2
	}
	if s.Platform != "" {
		return 1
	}
	return 0
}

// Grant is an explicit allow or deny for a node or wildcard in a scope.
type Grant struct {
	Node   Node
	Effect Effect
	Scope  Scope
}

// Validate rejects malformed nodes, scopes, and non-grant effects.
func (g Grant) Validate() error {
	if err := g.Node.Validate(); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidGrant, err)
	}
	if err := g.Scope.Validate(); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidGrant, err)
	}
	if g.Effect != Allow && g.Effect != Deny {
		return fmt.Errorf("%w: effect %d", ErrInvalidGrant, g.Effect)
	}
	return nil
}
