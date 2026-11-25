#!/usr/bin/env bash
set -euo pipefail

# Apply the MiniGraph site's manifests to the shared k8s cluster and restart it.
# Images now come from .github/workflows/deploy.yml (push to master builds and ships).
#
#   ops/deploy.sh

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
KUBECTL=("$ROOT/ops/ssh.sh" kubectl)

echo "==> Deploying minigraph-site (minigraph.cite.co.il)"

echo "==> Applying manifests (ops/k8s.yaml)..."
"${KUBECTL[@]}" apply -f - < "$ROOT/ops/k8s.yaml"

echo "==> Rolling out..."
"${KUBECTL[@]}" rollout restart deployment/minigraph-site -n minigraph
"${KUBECTL[@]}" rollout status deployment/minigraph-site -n minigraph --timeout=180s

echo "==> Done: https://minigraph.cite.co.il"
