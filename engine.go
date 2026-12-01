package kagi

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Engine evaluates application grants from an immutable list of providers.
// The zero value is a valid deny-by-default engine. Native Discord permissions
// are intentionally outside this engine: use the Discord adapter with a
// trusted effective mask. Engines are safe for concurrent use if providers are.
type Engine struct {
	providers []Provider
}

// New creates an engine with providers in the given order. Order breaks
// otherwise identical ties for explanations only, never authorization.
func New(providers ...Provider) *Engine {
	return &Engine{providers: slices.Clone(providers)}
}

// Check evaluates a single concrete permission node.
func (e *Engine) Check(ctx context.Context, subject Subject, scope Scope, node Node) (Decision, error) {
	decisions, err := e.CheckAll(ctx, subject, scope, node)
	if err != nil {
		return Decision{Node: node, ProviderIndex: -1}, err
	}
	return decisions[0], nil
}

// Has reports whether the requested node is allowed.
func (e *Engine) Has(ctx context.Context, subject Subject, scope Scope, node Node) (bool, error) {
	d, err := e.Check(ctx, subject, scope, node)
	return d.Allowed, err
}

// HasAll requires every requested node. An empty request is true after
// context and identity validation.
func (e *Engine) HasAll(ctx context.Context, subject Subject, scope Scope, nodes ...Node) (bool, error) {
	decisions, err := e.CheckAll(ctx, subject, scope, nodes...)
	if err != nil {
		return false, err
	}
	for _, d := range decisions {
		if !d.Allowed {
			return false, nil
		}
	}
	return true, nil
}

// HasAny requires at least one requested node. An empty request is false.
func (e *Engine) HasAny(ctx context.Context, subject Subject, scope Scope, nodes ...Node) (bool, error) {
	decisions, err := e.CheckAll(ctx, subject, scope, nodes...)
	if err != nil {
		return false, err
	}
	for _, d := range decisions {
		if d.Allowed {
			return true, nil
		}
	}
	return false, nil
}

type candidate struct {
	grant    Grant
	provider int
}

// CheckAll evaluates nodes in input order using one resolution per provider.
// Provider failure or malformed data aborts the whole evaluation. There is no
// cross-provider transactional snapshot; each provider supplies its own view.
func (e *Engine) CheckAll(ctx context.Context, subject Subject, scope Scope, nodes ...Node) ([]Decision, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if subject.ID == "" {
		return nil, ErrInvalidSubject
	}
	for _, role := range subject.Roles {
		if role == "" || scope.GuildID == "" {
			return nil, ErrInvalidSubject
		}
	}
	if err := scope.Validate(); err != nil || scope.Platform == "" {
		return nil, ErrInvalidScope
	}

	decisions := make([]Decision, len(nodes))
	needsProviders := false
	for i, node := range nodes {
		if err := node.Validate(); err != nil {
			return nil, fmt.Errorf("%w: %w", ErrInvalidRequest, err)
		}
		if node.IsPattern() {
			return nil, fmt.Errorf("%w: wildcard request %q", ErrInvalidRequest, node)
		}
		decisions[i] = Decision{Node: node, ProviderIndex: -1, Reason: NoMatchingGrant}
		if node == "discord" || strings.HasPrefix(string(node), "discord.") {
			decisions[i].Reason = ReservedNode
		} else {
			needsProviders = true
		}
	}

	var candidates []candidate
	if needsProviders {
		for i, provider := range e.providers {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			if provider == nil {
				return nil, fmt.Errorf("provider %d: %w", i, ErrInvalidProvider)
			}
			caller := subject
			caller.Roles = slices.Clone(subject.Roles)
			grants, err := provider.Resolve(ctx, caller, scope)
			if err != nil {
				return nil, fmt.Errorf("provider %d: %w", i, err)
			}
			for _, grant := range grants {
				if err := grant.Validate(); err != nil {
					return nil, fmt.Errorf("provider %d: %w", i, err)
				}
				if grant.Scope.Matches(scope) {
					candidates = append(candidates, candidate{grant, i})
				}
			}
		}
	}

	for i := range decisions {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		d := &decisions[i]
		if d.Reason == ReservedNode {
			continue
		}
		var best *candidate
		for j := range candidates {
			c := &candidates[j]
			if c.grant.Node.Match(d.Node) && (best == nil || outranks(c.grant, best.grant)) {
				best = c
			}
		}
		if best != nil {
			g := best.grant
			d.Matched = &g
			d.ProviderIndex = best.provider
			d.Effect = g.Effect
			d.Allowed = g.Effect == Allow
			d.Reason = MatchedGrant
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return decisions, nil
}

// outranks applies scope, node specificity, then deny-on-tie. Two matching
// patterns of equal length necessarily describe the same prefix.
func outranks(a, b Grant) bool {
	if x, y := a.Scope.specificity(), b.Scope.specificity(); x != y {
		return x > y
	}
	if x, y := a.Node.IsPattern(), b.Node.IsPattern(); x != y {
		return !x
	}
	if x, y := len(a.Node), len(b.Node); x != y {
		return x > y
	}
	return a.Effect == Deny && b.Effect != Deny
}
