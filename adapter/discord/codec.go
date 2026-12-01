package discord

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/aliceblackrose/kagi"
)

// ErrUnknownNode indicates a node without an exact native Discord flag.
var ErrUnknownNode = errors.New("unknown Discord permission node")

// ErrInvalidMask indicates an invalid or out-of-range unsigned decimal mask.
var ErrInvalidMask = errors.New("invalid Discord permission mask")

// KnownMask returns the union of all supported native flags.
func KnownMask() uint64 {
	var mask uint64
	for _, flag := range flags {
		mask |= flag.Mask
	}
	return mask
}

// Decode returns the set nodes in ascending bit order and any unknown bits.
// It does not expand Administrator or apply permission overwrites.
func Decode(mask uint64) (nodes []kagi.Node, unknown uint64) {
	unknown = mask
	for _, flag := range flags {
		if mask&flag.Mask != 0 {
			nodes = append(nodes, flag.Node)
			unknown &^= flag.Mask
		}
	}
	return nodes, unknown
}

// Encode maps concrete native nodes to a mask. Duplicate nodes are harmless.
// Unknown nodes and wildcard patterns return an error and a zero mask.
func Encode(nodes ...kagi.Node) (uint64, error) {
	var mask uint64
	for _, node := range nodes {
		bit, ok := lookup(node)
		if !ok {
			return 0, fmt.Errorf("%w: %q", ErrUnknownNode, node)
		}
		mask |= bit
	}
	return mask, nil
}

// Has checks the literal bit for a known node. Unknown nodes return false.
// Administrator does not imply other bits in this raw check.
func Has(mask uint64, node kagi.Node) bool {
	bit, ok := lookup(node)
	return ok && mask&bit != 0
}

func lookup(node kagi.Node) (uint64, bool) {
	for _, flag := range flags {
		if flag.Node == node {
			return flag.Mask, true
		}
	}
	return 0, false
}

// ParseMask parses Discord's unsigned decimal string representation up to 64 bits.
// Larger values are rejected rather than silently truncated.
func ParseMask(raw string) (uint64, error) {
	if raw == "" {
		return 0, ErrInvalidMask
	}
	for _, c := range raw {
		if c < '0' || c > '9' {
			return 0, fmt.Errorf("%w: %q", ErrInvalidMask, raw)
		}
	}
	mask, err := strconv.ParseUint(raw, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%w: %v", ErrInvalidMask, err)
	}
	return mask, nil
}

// FormatMask serializes a mask in Discord's unsigned decimal format.
func FormatMask(mask uint64) string {
	return strconv.FormatUint(mask, 10)
}
