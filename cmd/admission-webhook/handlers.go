package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	irv1 "github.com/dpu-platform/platform/api/ir/v1"
	tenantv1 "github.com/dpu-platform/platform/api/tenant/v1"
	"github.com/dpu-platform/platform/internal/webhook/signing"
	"github.com/dpu-platform/platform/internal/webhook/validating"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"
)

// --- validating handlers ---

// vnicValidator is a validating admission handler for VNIC objects.
type vnicValidator struct{}

// Handle validates a VNIC admission request.
func (h *vnicValidator) Handle(ctx context.Context, req admission.Request) admission.Response {
	var obj irv1.VNIC
	if err := json.Unmarshal(req.Object.Raw, &obj); err != nil {
		return admission.Errored(http.StatusBadRequest, err)
	}
	v := validating.NewIRObjectValidator()
	if err := v.Validate(ctx, &obj); err != nil {
		return admission.Denied(err.Error())
	}
	return admission.Allowed("")
}

// dpuCapabilityValidator is a validating admission handler for DPUCapability objects.
type dpuCapabilityValidator struct{}

// Handle validates a DPUCapability admission request.
func (h *dpuCapabilityValidator) Handle(ctx context.Context, req admission.Request) admission.Response {
	var obj irv1.DPUCapability
	if err := json.Unmarshal(req.Object.Raw, &obj); err != nil {
		return admission.Errored(http.StatusBadRequest, err)
	}
	v := validating.NewDPUCapabilityValidator()
	if err := v.Validate(ctx, &obj); err != nil {
		return admission.Denied(err.Error())
	}
	return admission.Allowed("")
}

// networkIntentValidator is a validating admission handler for NetworkIntent objects.
type networkIntentValidator struct {
	catalog validating.SKULookup
}

// Handle validates a NetworkIntent admission request.
func (h *networkIntentValidator) Handle(ctx context.Context, req admission.Request) admission.Response {
	var obj tenantv1.NetworkIntent
	if err := json.Unmarshal(req.Object.Raw, &obj); err != nil {
		return admission.Errored(http.StatusBadRequest, err)
	}
	v := validating.NewNetworkIntentValidator(h.catalog)
	if err := v.Validate(ctx, &obj); err != nil {
		return admission.Denied(err.Error())
	}
	return admission.Allowed("")
}

// --- mutating handler ---

// signingHandler is a mutating admission handler that signs IR objects.
type signingHandler struct {
	mut *signing.Mutator
}

// Handle mutates an IR object by adding a detached signature.
func (h *signingHandler) Handle(ctx context.Context, req admission.Request) admission.Response {
	obj, err := decodeIR(req)
	if err != nil {
		return admission.Errored(http.StatusBadRequest, err)
	}
	if err := h.mut.Mutate(ctx, obj); err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	mutated, err := json.Marshal(obj)
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, fmt.Errorf("marshal mutated object: %w", err))
	}
	return admission.PatchResponseFromRaw(req.Object.Raw, mutated)
}

// decodeIR unmarshals the admission request into the concrete IR type based on
// req.Kind.Kind. The 9 cases match the specOf switch in signing/mutator.go.
func decodeIR(req admission.Request) (interface{}, error) {
	switch req.Kind.Kind {
	case "VNIC":
		var obj irv1.VNIC
		if err := json.Unmarshal(req.Object.Raw, &obj); err != nil {
			return nil, err
		}
		return &obj, nil
	case "L2Domain":
		var obj irv1.L2Domain
		if err := json.Unmarshal(req.Object.Raw, &obj); err != nil {
			return nil, err
		}
		return &obj, nil
	case "L3Router":
		var obj irv1.L3Router
		if err := json.Unmarshal(req.Object.Raw, &obj); err != nil {
			return nil, err
		}
		return &obj, nil
	case "RouteTable":
		var obj irv1.RouteTable
		if err := json.Unmarshal(req.Object.Raw, &obj); err != nil {
			return nil, err
		}
		return &obj, nil
	case "Encapsulation":
		var obj irv1.Encapsulation
		if err := json.Unmarshal(req.Object.Raw, &obj); err != nil {
			return nil, err
		}
		return &obj, nil
	case "FirewallPolicy":
		var obj irv1.FirewallPolicy
		if err := json.Unmarshal(req.Object.Raw, &obj); err != nil {
			return nil, err
		}
		return &obj, nil
	case "FirewallBinding":
		var obj irv1.FirewallBinding
		if err := json.Unmarshal(req.Object.Raw, &obj); err != nil {
			return nil, err
		}
		return &obj, nil
	case "IPsecTunnel":
		var obj irv1.IPsecTunnel
		if err := json.Unmarshal(req.Object.Raw, &obj); err != nil {
			return nil, err
		}
		return &obj, nil
	case "MACsecLink":
		var obj irv1.MACsecLink
		if err := json.Unmarshal(req.Object.Raw, &obj); err != nil {
			return nil, err
		}
		return &obj, nil
	default:
		return nil, fmt.Errorf("unsupported IR kind %q", req.Kind.Kind)
	}
}
