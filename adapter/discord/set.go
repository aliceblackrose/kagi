package discord

import (
	"encoding/json"
	"fmt"
	"math"
	"net/url"

	"github.com/aliceblackrose/kagi"
)

// Permissions is an immutable native Discord permission set. Construct it
// with named nodes or read it directly from a Discord payload. Its zero value
// is an empty set. Unknown incoming bits survive edits and serialization.
type Permissions struct {
	mask uint64
}

// NewPermissions constructs a set from concrete native permission nodes.
// Custom nodes, wildcard patterns and unknown names are rejected.
func NewPermissions(nodes ...kagi.Node) (Permissions, error) {
	mask, err := Encode(nodes...)
	return Permissions{mask: mask}, err
}

// PermissionsFromNames constructs a set from string-based configuration.
func PermissionsFromNames(names ...string) (Permissions, error) {
	nodes := make([]kagi.Node, len(names))
	for i, name := range names {
		nodes[i] = kagi.Node(name)
	}
	return NewPermissions(nodes...)
}

// MustPermissions is for statically known nodes only. It panics on invalid input.
func MustPermissions(nodes ...kagi.Node) Permissions {
	p, err := NewPermissions(nodes...)
	if err != nil {
		panic(err)
	}
	return p
}

// FromMask wraps an unsigned mask supplied by a Discord client.
func FromMask(mask uint64) Permissions { return Permissions{mask: mask} }

// FromDiscordGo reads a DiscordGo v0.29 member, role or overwrite int64 field.
// Negative inputs are rejected rather than treated as trusted permission bits.
func FromDiscordGo(mask int64) (Permissions, error) {
	if mask < 0 {
		return Permissions{}, ErrInvalidMask
	}
	return FromMask(uint64(mask)), nil
}

// ParsePermissions reads the decimal representation returned by Discord.
func ParsePermissions(raw string) (Permissions, error) {
	mask, err := ParseMask(raw)
	return Permissions{mask: mask}, err
}

// Nodes returns known nodes in ascending flag order, as a detached slice.
func (p Permissions) Nodes() []kagi.Node {
	nodes, _ := Decode(p.mask)
	return nodes
}

// Names returns native permission names for string-based command APIs.
func (p Permissions) Names() []string {
	nodes := p.Nodes()
	names := make([]string, len(nodes))
	for i, node := range nodes {
		names[i] = string(node)
	}
	return names
}

// HasUnknown reports whether the value contains flags not in the catalog.
func (p Permissions) HasUnknown() bool { return p.mask&^KnownMask() != 0 }

// Has checks a concrete native permission without expanding Administrator.
func (p Permissions) Has(node kagi.Node) bool { return Has(p.mask, node) }

// HasAll requires every named permission. Empty input is true.
func (p Permissions) HasAll(nodes ...kagi.Node) bool {
	mask, err := Encode(nodes...)
	return err == nil && p.mask&mask == mask
}

// HasAny requires at least one named permission. Empty or invalid input is false.
func (p Permissions) HasAny(nodes ...kagi.Node) bool {
	mask, err := Encode(nodes...)
	return err == nil && p.mask&mask != 0
}

// With returns a new set containing the specified permissions.
func (p Permissions) With(nodes ...kagi.Node) (Permissions, error) {
	mask, err := Encode(nodes...)
	if err != nil {
		return p, err
	}
	return FromMask(p.mask | mask), nil
}

// Without returns a new set without the specified permissions.
func (p Permissions) Without(nodes ...kagi.Node) (Permissions, error) {
	mask, err := Encode(nodes...)
	if err != nil {
		return p, err
	}
	return FromMask(p.mask &^ mask), nil
}

// Union combines two native sets, including their unknown bits.
func (p Permissions) Union(other Permissions) Permissions {
	return FromMask(p.mask | other.mask)
}

// Intersection retains flags shared by both sets.
func (p Permissions) Intersection(other Permissions) Permissions {
	return FromMask(p.mask & other.mask)
}

// Mask exposes the unsigned mask for low-level APIs. Most users need only
// Nodes, Has, JSON serialization or the DiscordGo conversion helpers.
func (p Permissions) Mask() uint64 { return p.mask }

// String returns Discord's decimal wire representation.
func (p Permissions) String() string { return FormatMask(p.mask) }

// DiscordGo converts to DiscordGo's signed permission fields and API parameters.
func (p Permissions) DiscordGo() (int64, error) {
	if p.mask > math.MaxInt64 {
		return 0, fmt.Errorf("%w: cannot represent unsigned mask in DiscordGo int64", ErrInvalidMask)
	}
	return int64(p.mask), nil
}

// DiscordGoPtr returns a pointer for optional fields such as RoleParams.Permissions
// and ApplicationCommand.DefaultMemberPermissions. Empty is a non-nil zero.
func (p Permissions) DiscordGoPtr() (*int64, error) {
	mask, err := p.DiscordGo()
	if err != nil {
		return nil, err
	}
	return &mask, nil
}

// ToDiscordGo builds a signed mask directly from permission names.
func ToDiscordGo(nodes ...kagi.Node) (int64, error) {
	p, err := NewPermissions(nodes...)
	if err != nil {
		return 0, err
	}
	return p.DiscordGo()
}

// DefaultMemberPermissions builds a slash command's optional native default
// from nodes. Empty explicitly disables commands by default for non-admins;
// omit the field (nil) if no native default restriction is intended.
func DefaultMemberPermissions(nodes ...kagi.Node) (*int64, error) {
	p, err := NewPermissions(nodes...)
	if err != nil {
		return nil, err
	}
	return p.DiscordGoPtr()
}

// InviteURL builds a standard bot installation URL. The selected permissions
// are requested for the bot, not granted to the invoking member.
func (p Permissions) InviteURL(applicationID string) (string, error) {
	if applicationID == "" {
		return "", fmt.Errorf("empty Discord application ID")
	}
	for _, c := range applicationID {
		if c < '0' || c > '9' {
			return "", fmt.Errorf("invalid Discord application ID")
		}
	}
	q := url.Values{
		"client_id":   {applicationID},
		"permissions": {p.String()},
		"scope":       {"bot applications.commands"},
	}
	return (&url.URL{Scheme: "https", Host: "discord.com", Path: "/oauth2/authorize", RawQuery: q.Encode()}).String(), nil
}

// MarshalText encodes the decimal wire representation.
func (p Permissions) MarshalText() ([]byte, error) { return []byte(p.String()), nil }

// UnmarshalText validates before replacing the previous value.
func (p *Permissions) UnmarshalText(raw []byte) error {
	next, err := ParsePermissions(string(raw))
	if err != nil {
		return err
	}
	*p = next
	return nil
}

// MarshalJSON emits a quoted decimal string, as required by the Discord API.
func (p Permissions) MarshalJSON() ([]byte, error) {
	return json.Marshal(p.String())
}

// UnmarshalJSON accepts quoted decimal strings only. A missing field should be
// represented by a pointer; null is not a valid permission set value.
func (p *Permissions) UnmarshalJSON(data []byte) error {
	var raw *string
	if err := json.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidMask, err)
	}
	if raw == nil {
		return ErrInvalidMask
	}
	return p.UnmarshalText([]byte(*raw))
}
