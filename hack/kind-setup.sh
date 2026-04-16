#!/usr/bin/env bash
set -euo pipefail
CLUSTER=${CLUSTER:-dpu-platform-e2e}
kind delete cluster --name "$CLUSTER" >/dev/null 2>&1 || true
kind create cluster --name "$CLUSTER" --wait 60s
kubectl apply -f config/crd/bases/
# Webhook deployment + service + self-signed certs applied by the test harness.
