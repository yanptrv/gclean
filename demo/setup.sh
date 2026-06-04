#!/usr/bin/env bash
set -euo pipefail

ROOT=/tmp/gclean-demo
rm -rf "$ROOT"
mkdir -p "$ROOT/origins" "$ROOT/work"

export GIT_AUTHOR_NAME=demo GIT_AUTHOR_EMAIL=demo@demo.dev
export GIT_COMMITTER_NAME=demo GIT_COMMITTER_EMAIL=demo@demo.dev

make_repo() {
  local name=$1 branch=$2 origin_commits=$3 state=$4
  git init -q -b master "$ROOT/origins/$name"
  git -C "$ROOT/origins/$name" commit -q --allow-empty -m "init"
  git clone -q "$ROOT/origins/$name" "$ROOT/work/$name"
  for ((i = 0; i < origin_commits; i++)); do
    git -C "$ROOT/origins/$name" commit -q --allow-empty -m "change $i"
  done
  git -C "$ROOT/work/$name" fetch -q origin
  if [ -n "$branch" ]; then
    git -C "$ROOT/work/$name" checkout -q -b "$branch"
  fi
  if [ "$state" = "dirty" ]; then
    echo wip >"$ROOT/work/$name/wip.txt"
  fi
}

make_repo payment-service feature/refund-flow 4 clean
make_repo billing-api fix/invoice-rounding 2 clean
make_repo web-portal feature/new-dashboard 0 dirty
make_repo auth-service "" 3 clean
make_repo notifications "" 0 clean
make_repo data-pipeline chore/upgrade-deps 1 clean
