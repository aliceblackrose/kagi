// Package kagi provides platform-independent permission nodes and matching.
package kagi

import (
	"errors"
	"fmt"
	"strings"
)

// Node is a case-sensitive, dot-delimited permission name or grant pattern.
type Node string

// ErrInvalidNode indicates malformed permission syntax.
var ErrInvalidNode = errors.New("invalid permission node")

// Parse validates a node or terminal wildcard pattern without normalizing it.
func Parse(raw string) (Node, error) {
	n := Node(raw)
	if err := n.Validate(); err != nil {
		return "", err
	}
	return n, nil
}

// Validate accepts nonempty ASCII segments made of lowercase letters, digits,
// underscores and hyphens. A single wildcard may appear only as the last
// complete segment. The global pattern "*" is also valid.
func (n Node) Validate() error {
	parts := strings.Split(string(n), ".")
	for i, part := range parts {
		if part == "*" && i == len(parts)-1 {
			continue
		}
		if part == "" {
			return fmt.Errorf("%w: %q", ErrInvalidNode, n)
		}
		for _, c := range part {
			if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '_' || c == '-') {
				return fmt.Errorf("%w: %q", ErrInvalidNode, n)
			}
		}
	}
	return nil
}

// IsPattern reports whether n is a valid wildcard pattern.
func (n Node) IsPattern() bool {
	return n.Validate() == nil && (n == "*" || strings.HasSuffix(string(n), ".*"))
}

// Match reports whether a valid grant pattern matches a concrete requested
// node. Wildcards match descendants, not the namespace itself. Invalid inputs
// and wildcard requests never match.
func (n Node) Match(request Node) bool {
	if n.Validate() != nil || request.Validate() != nil || request.IsPattern() {
		return false
	}
	if n == "*" || n == request {
		return true
	}
	return strings.HasSuffix(string(n), ".*") &&
		strings.HasPrefix(string(request), strings.TrimSuffix(string(n), "*"))
}
