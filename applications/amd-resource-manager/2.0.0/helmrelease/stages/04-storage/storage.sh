#!/bin/sh
#
# Stage 04 — StorageClass validation
#
# Stage 00 selects the cluster's default StorageClass (the one annotated
# `storageclass.kubernetes.io/is-default-class`) and passes it to this stage as
# STORAGE_CLASS. This script checks that the class exists. It does not create,
# copy, rename, or modify any StorageClass, and it does not use the literal name
# `default`.
#
# Notes:
# - STORAGE_CLASS comes from stage 00 through Flux substitution.
# - Missing or empty discovery data is fatal.
set -eu

log() {
  printf '[airm-storage] %s\n' "$*"
}

fail() {
  log "ERROR: $*"
  exit 1
}

[ -n "$STORAGE_CLASS" ] || fail "discovered StorageClass is empty"
kubectl get storageclass "$STORAGE_CLASS" >/dev/null 2>&1 || fail \
  "StorageClass '$STORAGE_CLASS' does not exist"
log "StorageClass '$STORAGE_CLASS' exists; AIRM PersistentVolumeClaims use it"
