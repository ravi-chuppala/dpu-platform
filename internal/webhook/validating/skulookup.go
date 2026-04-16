package validating

import "context"

// SKULookup abstracts catalog existence checks so the NetworkIntent validator
// can verify that a referenced SKU exists without coupling to a concrete
// catalog client (lister, API reader, fake, etc.).
type SKULookup interface {
	// Exists reports whether a SKU with the given name is registered.
	// Implementations return (false, err) on lookup failure so callers can
	// distinguish "not found" from "transient error" if desired; the
	// NetworkIntent validator treats either as a rejection.
	Exists(ctx context.Context, name string) (bool, error)
}

// FakeSKULookup is a map-backed SKULookup for tests. Presence of a key means
// the SKU exists; the value is unused.
type FakeSKULookup map[string]struct{}

// Exists implements SKULookup.
func (f FakeSKULookup) Exists(_ context.Context, name string) (bool, error) {
	_, ok := f[name]
	return ok, nil
}
