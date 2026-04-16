package sign_test

import (
	"context"
	"encoding/base64"
	"errors"
	"testing"

	irv1 "github.com/dpu-platform/platform/api/ir/v1"
	"github.com/dpu-platform/platform/internal/kms/memory"
	"github.com/dpu-platform/platform/internal/sign"
)

func TestSignAndVerifyRoundTrip(t *testing.T) {
	ctx := context.Background()
	s, err := memory.New()
	if err != nil {
		t.Fatalf("kms: %v", err)
	}
	spec := map[string]interface{}{
		"tenantID": "tenant-abc",
		"requirements": map[string]interface{}{
			"features": []interface{}{"vxlan", "stateful-fw"},
		},
	}
	sig, err := sign.SignSpec(ctx, s, spec)
	if err != nil {
		t.Fatalf("SignSpec: %v", err)
	}
	if sig.KeyID == "" {
		t.Fatalf("empty keyID")
	}
	if _, err := base64.StdEncoding.DecodeString(sig.Value); err != nil {
		t.Fatalf("signature not valid base64: %v", err)
	}

	if err := sign.VerifySpec(ctx, s, spec, sig); err != nil {
		t.Fatalf("VerifySpec: %v", err)
	}
}

func TestVerifyRejectsTamperedSpec(t *testing.T) {
	ctx := context.Background()
	s, err := memory.New()
	if err != nil {
		t.Fatalf("kms: %v", err)
	}
	spec := map[string]interface{}{"tenantID": "a"}
	sig, err := sign.SignSpec(ctx, s, spec)
	if err != nil {
		t.Fatalf("SignSpec: %v", err)
	}

	tampered := map[string]interface{}{"tenantID": "b"}
	err = sign.VerifySpec(ctx, s, tampered, sig)
	if err == nil {
		t.Fatalf("expected verify to fail on tampered spec")
	}
	if !errors.Is(err, sign.ErrInvalidSignature) {
		t.Errorf("expected ErrInvalidSignature, got %v", err)
	}
}

func TestVerifyRejectsUnknownKeyID(t *testing.T) {
	ctx := context.Background()
	s, err := memory.New()
	if err != nil {
		t.Fatalf("kms: %v", err)
	}
	spec := map[string]interface{}{"tenantID": "a"}
	sig := &irv1.Signature{KeyID: "bogus-key", Value: "AAAA"}
	err = sign.VerifySpec(ctx, s, spec, sig)
	if err == nil {
		t.Fatalf("expected verify to fail on unknown key")
	}
	if !errors.Is(err, sign.ErrInvalidSignature) {
		t.Errorf("expected ErrInvalidSignature, got %v", err)
	}
}
