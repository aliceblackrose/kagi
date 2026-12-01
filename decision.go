package kagi

// Reason describes the outcome of a successful evaluation.
type Reason string

const (
	NoMatchingGrant Reason = "no_matching_grant"
	MatchedGrant    Reason = "matched_grant"
	ReservedNode    Reason = "reserved_native_namespace"
)

// Decision explains an evaluation. ProviderIndex identifies the winning
// provider in construction order, or -1 if no grant was selected.
// Matched is a detached copy of the winning grant.
type Decision struct {
	Node          Node
	Allowed       bool
	Effect        Effect
	Matched       *Grant
	ProviderIndex int
	Reason        Reason
}
