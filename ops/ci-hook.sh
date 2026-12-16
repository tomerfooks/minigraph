#!/bin/sh
# ci-deploy hook, run after ops/build.sh ships an image. Installed on `main` as
# /etc/ci-deploy/hooks/minigraph-site by devine's cluster/ci-deploy-install.sh
#   main minigraph ~/.ssh/ci-minigraph.pub minigraph-site=tomerfooks/minigraph-site:=ops/ci-hook.sh
# never by CI. Runs as ubuntu after ci-deploy imported
# IMAGE=tomerfooks/minigraph-site:<sha> together with :latest, which ops/k8s.yaml names.
# Restarts the Deployment and waits; never applies manifests or secrets.
set -eu
: "${IMAGE:?}"
kubectl -n minigraph rollout restart deploy/minigraph-site
kubectl -n minigraph rollout status deploy/minigraph-site --timeout=180s
