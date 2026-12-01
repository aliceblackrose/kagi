package discord

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/aliceblackrose/kagi"
)

// Native decision reasons distinguish absent bits, missing evidence and
// unknown flags from application grants.
const (
	NativeAllowed     kagi.Reason = "native_bit_present"
	NativeDenied      kagi.Reason = "native_bit_absent"
	NativeUnavailable kagi.Reason = "native_mask_unavailable"
	NativeUnknown     kagi.Reason = "unknown_native_node"
)

// ErrEvidenceMismatch means a permission snapshot does not belong to the
// authenticated subject and exact request scope.
var ErrEvidenceMismatch = errors.New("Discord permission evidence mismatch")

// EffectivePermissions binds an already-resolved native member mask to its
// subject and scope. It does not authenticate the mask or compute permissions.
// The caller must obtain it from a trusted Discord interaction or resolver.
type EffectivePermissions struct {
	subjectID string
	scope     kagi.Scope
	mask      uint64
}

// NewEffectivePermissions binds a trusted effective mask to a guild context.
// A zero mask is valid evidence, distinct from missing evidence.
func NewEffectivePermissions(subjectID string, scope kagi.Scope, mask uint64) (EffectivePermissions, error) {
	return NewEffectivePermissionsFromSet(subjectID, scope, FromMask(mask))
}

// NewEffectivePermissionsFromDiscordGo binds a trusted member.Permissions
// value directly, without a manual integer conversion.
func NewEffectivePermissionsFromDiscordGo(subjectID string, scope kagi.Scope, mask int64) (EffectivePermissions, error) {
	p, err := FromDiscordGo(mask)
	if err != nil {
		return EffectivePermissions{}, err
	}
	return NewEffectivePermissionsFromSet(subjectID, scope, p)
}

// NewEffectivePermissionsFromSet binds a permission set obtained from a trusted
// effective member snapshot. A constructed set is not proof of authorization.
func NewEffectivePermissionsFromSet(subjectID string, scope kagi.Scope, permissions Permissions) (EffectivePermissions, error) {
	if subjectID == "" {
		return EffectivePermissions{}, kagi.ErrInvalidSubject
	}
	if scope.Validate() != nil || scope.Platform != "discord" || scope.GuildID == "" {
		return EffectivePermissions{}, kagi.ErrInvalidScope
	}
	return EffectivePermissions{subjectID: subjectID, scope: scope, mask: permissions.Mask()}, nil
}

// Request contains the authenticated caller and their exact Discord context.
// Native may be nil (for example in a direct message). Role IDs must be trusted.
type Request struct {
	Subject kagi.Subject
	Scope   kagi.Scope
	Native  *EffectivePermissions
}

// Authorizer combines native Discord checks and application authorization
// without treating either source as a grant for the other namespace.
// The zero value supports native checks and denies all application nodes.
type Authorizer struct {
	engine *kagi.Engine
}

// NewAuthorizer wraps an application engine. A nil engine denies application
// nodes by default. It does not disable native checks.
func NewAuthorizer(engine *kagi.Engine) *Authorizer {
	return &Authorizer{engine: engine}
}

// CheckAll evaluates all nodes in order. The application engine resolves
// each provider once. Native decisions use only the supplied effective mask;
// Administrator is not expanded and unknown native nodes never match.
func (a Authorizer) CheckAll(ctx context.Context, req Request, nodes ...kagi.Node) ([]kagi.Decision, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if req.Scope.Platform != "discord" {
		return nil, kagi.ErrInvalidScope
	}
	// Copy evidence before evaluating application providers.
	var evidence EffectivePermissions
	available := req.Native != nil
	if available {
		evidence = *req.Native
		if evidence.subjectID == "" || evidence.subjectID != req.Subject.ID || evidence.scope != req.Scope {
			return nil, ErrEvidenceMismatch
		}
	}
	engine := a.engine
	if engine == nil {
		engine = kagi.New()
	}
	decisions, err := engine.CheckAll(ctx, req.Subject, req.Scope, nodes...)
	if err != nil {
		return nil, err
	}
	for i := range decisions {
		d := &decisions[i]
		if d.Node != "discord" && !strings.HasPrefix(string(d.Node), "discord.") {
			continue
		}
		if _, known := lookup(d.Node); !known {
			d.Reason = NativeUnknown
			continue
		}
		if !available {
			d.Reason = NativeUnavailable
			continue
		}
		d.Allowed = Has(evidence.mask, d.Node)
		if d.Allowed {
			d.Effect = kagi.Allow
			d.Reason = NativeAllowed
		} else {
			d.Effect = kagi.Deny
			d.Reason = NativeDenied
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return decisions, nil
}

// Check evaluates one concrete node and returns its explanation.
func (a Authorizer) Check(ctx context.Context, req Request, node kagi.Node) (kagi.Decision, error) {
	ds, err := a.CheckAll(ctx, req, node)
	if err != nil {
		return kagi.Decision{Node: node, ProviderIndex: -1}, err
	}
	if len(ds) != 1 {
		return kagi.Decision{Node: node, ProviderIndex: -1}, fmt.Errorf("%w: unexpected decision count", kagi.ErrInvalidRequest)
	}
	return ds[0], nil
}

// Has reports whether one node is allowed.
func (a Authorizer) Has(ctx context.Context, req Request, node kagi.Node) (bool, error) {
	d, err := a.Check(ctx, req, node)
	return d.Allowed, err
}

// HasAll requires every native and application node. An empty request is true
// after validating context and identity.
func (a Authorizer) HasAll(ctx context.Context, req Request, nodes ...kagi.Node) (bool, error) {
	ds, err := a.CheckAll(ctx, req, nodes...)
	if err != nil {
		return false, err
	}
	for _, d := range ds {
		if !d.Allowed {
			return false, nil
		}
	}
	return true, nil
}

// HasAny requires at least one allowed node. An empty request is false.
// A provider error aborts the entire mixed evaluation, even if a native bit
// could otherwise allow a request.
func (a Authorizer) HasAny(ctx context.Context, req Request, nodes ...kagi.Node) (bool, error) {
	ds, err := a.CheckAll(ctx, req, nodes...)
	if err != nil {
		return false, err
	}
	for _, d := range ds {
		if d.Allowed {
			return true, nil
		}
	}
	return false, nil
}
