package validating

import (
	"context"

	irv1 "github.com/dpu-platform/platform/api/ir/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// K8sSKULookup implements SKULookup by reading SKUCatalog custom resources
// from the cluster via a controller-runtime client.
type K8sSKULookup struct {
	c client.Client
}

// NewK8sSKULookup constructs a K8sSKULookup backed by the given client.
func NewK8sSKULookup(c client.Client) *K8sSKULookup {
	return &K8sSKULookup{c: c}
}

// Exists reports whether a SKU with the given name is registered in any
// SKUCatalog CR. It lists all SKUCatalog objects and iterates their entries.
func (l *K8sSKULookup) Exists(ctx context.Context, name string) (bool, error) {
	var list irv1.SKUCatalogList
	if err := l.c.List(ctx, &list); err != nil {
		return false, err
	}
	for i := range list.Items {
		for _, entry := range list.Items[i].Spec.SKUs {
			if entry.Name == name {
				return true, nil
			}
		}
	}
	return false, nil
}
