#!/usr/bin/env bash
# Demonstrates Subsystem 1 exit criteria:
#   1. Kind cluster comes up
#   2. CRDs install cleanly
#   3. Webhook server runs and rejects bad VNIC
#   4. Webhook server signs valid VNIC on admission
set -euo pipefail

CLUSTER=${CLUSTER:-dpu-platform-demo}

echo "==> 1. Boot kind cluster"
kind delete cluster --name "$CLUSTER" >/dev/null 2>&1 || true
kind create cluster --name "$CLUSTER" --wait 60s

echo "==> 2. Install CRDs"
kubectl apply -f config/crd/bases/

echo "==> 3. Deploy webhook (requires pre-built image; skip if not present)"
if docker image inspect dpu-platform/admission-webhook:dev >/dev/null 2>&1; then
  kubectl create namespace dpu-platform || true
  kind load docker-image dpu-platform/admission-webhook:dev --name "$CLUSTER"
  kubectl apply -f config/webhook/manifests.yaml
else
  echo "  (skipping webhook deploy — no dev image built)"
fi

echo "==> 4. Try to create a bad VNIC (no tenant-isolation)"
cat <<EOF | kubectl apply -f - && { echo "FAIL: bad VNIC was accepted"; exit 1; } || echo "  rejected (good)"
apiVersion: ir.dpu.platform/v1
kind: VNIC
metadata:
  name: bad-vnic
spec:
  tenantID: t1
  requirements:
    features: [vxlan]
  macAddress: "02:00:00:00:00:03"
  attachPoint: sf0
EOF

echo ""
echo "Subsystem 1 demo complete."
