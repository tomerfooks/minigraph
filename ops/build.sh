#!/usr/bin/env bash
# Builds the site image from GitHub (pushed commits only) on theraplus's buildkitd and ships it
# to main's ci-deploy, which imports it and runs ops/ci-hook.sh (restart). Needs ~/Projects/DevOps.
#   ops/build.sh [ref]    default master
exec "${DEVOPS:-$HOME/Projects/DevOps}/buildkit/build.sh" minigraph-site main \
  https://github.com/tomerfooks/minigraph "${1:-master}" ops/Dockerfile tomerfooks/minigraph-site
