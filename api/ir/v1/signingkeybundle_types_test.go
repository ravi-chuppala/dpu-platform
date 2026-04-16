package v1_test

import (
	"testing"
	"time"

	irv1 "github.com/dpu-platform/platform/api/ir/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestSigningKeyBundlePreservesFields(t *testing.T) {
	notBefore := metav1.NewTime(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	notAfter := metav1.NewTime(time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC))

	b := irv1.SigningKeyBundle{
		ObjectMeta: metav1.ObjectMeta{Name: "default"},
		Spec: irv1.SigningKeyBundleSpec{
			ActiveKeyID: "key-a",
			Keys: []irv1.SigningKey{
				{
					KeyID:     "key-a",
					PublicKey: "AAAAC3NzaC1lZDI1NTE5AAAAIExamplePublicKeyBytesHere0123456789==",
					NotBefore: notBefore,
					NotAfter:  &notAfter,
				},
				{
					KeyID:     "key-b",
					PublicKey: "BBBBC3NzaC1lZDI1NTE5AAAAIExamplePublicKeyBytesHere0123456789==",
					NotBefore: notBefore,
					// NotAfter intentionally unset (nil pointer).
				},
			},
		},
	}

	if b.Spec.ActiveKeyID != "key-a" {
		t.Errorf("ActiveKeyID not preserved: got %q", b.Spec.ActiveKeyID)
	}
	if len(b.Spec.Keys) != 2 {
		t.Fatalf("expected 2 keys, got %d", len(b.Spec.Keys))
	}
	if b.Spec.Keys[0].KeyID != "key-a" {
		t.Errorf("Keys[0].KeyID not preserved")
	}
	if b.Spec.Keys[0].PublicKey == "" {
		t.Errorf("Keys[0].PublicKey not preserved")
	}
	if !b.Spec.Keys[0].NotBefore.Equal(&notBefore) {
		t.Errorf("Keys[0].NotBefore not preserved")
	}
	if b.Spec.Keys[0].NotAfter == nil {
		t.Fatalf("Keys[0].NotAfter must be non-nil when set")
	}
	if !b.Spec.Keys[0].NotAfter.Equal(&notAfter) {
		t.Errorf("Keys[0].NotAfter not preserved")
	}
	if b.Spec.Keys[1].NotAfter != nil {
		t.Errorf("Keys[1].NotAfter must be nil when omitted, got %v", b.Spec.Keys[1].NotAfter)
	}
}

func TestSigningKeyBundleRegistersWithScheme(t *testing.T) {
	if !hasKind(t, "SigningKeyBundle") {
		t.Errorf("SigningKeyBundle must be registered with SchemeBuilder via init()")
	}
}
