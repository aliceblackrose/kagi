package kagi

import "context"

// Provider returns grants applicable to the authenticated subject. Providers
// must be safe for concurrent use, respect cancellation, and return grants
// that remain stable while the caller copies them. The engine independently
// filters scope and validates every returned grant.
type Provider interface {
	Resolve(context.Context, Subject, Scope) ([]Grant, error)
}

// ProviderFunc adapts a function to Provider.
type ProviderFunc func(context.Context, Subject, Scope) ([]Grant, error)

func (f ProviderFunc) Resolve(ctx context.Context, subject Subject, scope Scope) ([]Grant, error) {
	if f == nil {
		return nil, ErrInvalidProvider
	}
	return f(ctx, subject, scope)
}
