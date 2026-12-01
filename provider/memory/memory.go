// Package memory implements a concurrency-safe in-memory Kagi grant provider.
package memory

import (
	"context"
	"fmt"
	"slices"
	"sync"

	"github.com/aliceblackrose/kagi"
)

type key struct {
	platform string
	guild    string
	id       string
}

// Store holds user and guild-role grants. Its zero value is ready to use.
// Do not copy a Store after first use. User IDs are platform-scoped; role IDs
// are platform-and-guild-scoped. Role membership comes from Subject.Roles.
type Store struct {
	mu    sync.RWMutex
	users map[key][]kagi.Grant
	roles map[key][]kagi.Grant
}

var _ kagi.Provider = (*Store)(nil)

// New returns an empty store.
func New() *Store { return &Store{} }

// SetUser atomically replaces all grants for a platform user. No grants
// removes the entry. Invalid input leaves the previous entry unchanged.
func (s *Store) SetUser(platform, id string, grants ...kagi.Grant) error {
	if platform == "" || id == "" {
		return kagi.ErrInvalidSubject
	}
	if err := validate(grants, platform, ""); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.users == nil {
		s.users = make(map[key][]kagi.Grant)
	}
	replace(s.users, key{platform: platform, id: id}, grants)
	return nil
}

// SetRole atomically replaces all grants for a guild role. A role's grants
// cannot escape that guild, even when a grant itself has global scope.
func (s *Store) SetRole(platform, guild, id string, grants ...kagi.Grant) error {
	if platform == "" || guild == "" || id == "" {
		return kagi.ErrInvalidSubject
	}
	if err := validate(grants, platform, guild); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.roles == nil {
		s.roles = make(map[key][]kagi.Grant)
	}
	replace(s.roles, key{platform, guild, id}, grants)
	return nil
}

func validate(grants []kagi.Grant, platform, guild string) error {
	for _, g := range grants {
		if err := g.Validate(); err != nil {
			return err
		}
		if (g.Scope.Platform != "" && g.Scope.Platform != platform) ||
			(guild != "" && g.Scope.GuildID != "" && g.Scope.GuildID != guild) {
			return fmt.Errorf("%w: grant outside assignment scope", kagi.ErrInvalidGrant)
		}
	}
	return nil
}

func replace(m map[key][]kagi.Grant, k key, grants []kagi.Grant) {
	if len(grants) == 0 {
		delete(m, k)
		return
	}
	m[k] = slices.Clone(grants)
}

// Resolve returns a detached, consistent snapshot of the caller's grants.
// Role order does not affect authorization. Repeated role IDs are ignored.
// Assignment scope is applied as a lower bound on each grant's specificity.
func (s *Store) Resolve(ctx context.Context, subject kagi.Subject, scope kagi.Scope) ([]kagi.Grant, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	var result []kagi.Grant
	add := func(grants []kagi.Grant, guild string) {
		for _, g := range grants {
			if g.Scope.Platform == "" {
				g.Scope.Platform = scope.Platform
			}
			if g.Scope.GuildID == "" && guild != "" {
				g.Scope.GuildID = guild
			}
			if g.Scope.Matches(scope) {
				result = append(result, g)
			}
		}
	}
	add(s.users[key{platform: scope.Platform, id: subject.ID}], "")
	if scope.GuildID != "" {
		seen := make(map[string]bool)
		for _, role := range subject.Roles {
			if seen[role] {
				continue
			}
			seen[role] = true
			add(s.roles[key{scope.Platform, scope.GuildID, role}], scope.GuildID)
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return result, nil
}
