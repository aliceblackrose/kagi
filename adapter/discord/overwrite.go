package discord

import (
	"errors"
)

// ErrConflictingOverwrite means the same flag appears in both allow and deny.
var ErrConflictingOverwrite = errors.New("conflicting Discord permission overwrite")

// Overwrite holds the native allow and deny sets for a Discord channel
// overwrite. Its zero value leaves all permissions unchanged.
type Overwrite struct {
	allow Permissions
	deny  Permissions
}

// NewOverwrite creates a channel overwrite from disjoint permission sets.
func NewOverwrite(allow, deny Permissions) (Overwrite, error) {
	if allow.mask&deny.mask != 0 {
		return Overwrite{}, ErrConflictingOverwrite
	}
	return Overwrite{allow: allow, deny: deny}, nil
}

// Allowed returns the allow set.
func (o Overwrite) Allowed() Permissions { return o.allow }

// Denied returns the deny set.
func (o Overwrite) Denied() Permissions { return o.deny }

// DiscordGo returns the allow and deny values for ChannelPermissionSet
// or DiscordGo's PermissionOverwrite fields.
func (o Overwrite) DiscordGo() (allow, deny int64, err error) {
	allow, err = o.allow.DiscordGo()
	if err != nil {
		return 0, 0, err
	}
	deny, err = o.deny.DiscordGo()
	if err != nil {
		return 0, 0, err
	}
	return allow, deny, nil
}

// OverwriteFromDiscordGo reads existing native allow and deny fields.
func OverwriteFromDiscordGo(allow, deny int64) (Overwrite, error) {
	a, err := FromDiscordGo(allow)
	if err != nil {
		return Overwrite{}, err
	}
	d, err := FromDiscordGo(deny)
	if err != nil {
		return Overwrite{}, err
	}
	return NewOverwrite(a, d)
}
