#!/usr/bin/env bash
# Copyright (c) 2026 Qumulo, Inc. All rights reserved.
# Use of this software is governed by the Qumulo CSI Driver License
# found in the LICENSE file at the root of this repository.
# SPDX-License-Identifier: LicenseRef-Qumulo-CSI-Driver-License

# Pulls what a customer pulls, the way a customer pulls it: with no
# credentials at all. Fails if any image or the chart cannot be fetched
# anonymously.
#
# Why: every other release and rescan check logs in to ghcr.io first, so a
# package that is private to the Qumulo organization passes all of them. The
# csi-addons sidecar package was exactly that from 26 to 29 Nov 2026 while
# every check stayed green; a customer's install failed with ImagePullBackOff.
#
# How: straight against the registry's v2 API with curl -- HEAD the manifest,
# and on a 401 fetch the anonymous bearer token the registry offers in
# WWW-Authenticate and try once more. No docker, no helm login, no credential
# helper, no ~/.docker/config.json is consulted, so nothing a runner or a
# laptop is logged in with can make a private package look public.
#
# Usage:
#   check-anonymous-pull.sh images REF...
#       each REF, e.g. ghcr.io/org/img:1.2.3 or registry.k8s.io/x@sha256:...
#   check-anonymous-pull.sh values VALUES_YAML [REF...]
#       every image pinned by digest in VALUES_YAML, plus each REF
#   check-anonymous-pull.sh chart OCI_CHART VERSION
#       `helm pull` OCI_CHART at VERSION with an empty registry config, then
#       every image the pulled chart deploys: each one pinned in its
#       values.yaml, and the controller and node images at its appVersion.
#       With SKIP_UNPUBLISHED=1, a version the registry has no chart for
#       (HTTP 404) is skipped rather than failed.
#
# Needs curl and python3; `chart` also needs helm.
set -euo pipefail

accept='application/vnd.oci.image.index.v1+json,application/vnd.oci.image.manifest.v1+json,application/vnd.docker.distribution.manifest.list.v2+json,application/vnd.docker.distribution.manifest.v2+json'
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
# Belt and braces for helm: nothing it could read holds a credential.
export DOCKER_CONFIG="$tmp/docker"
export HELM_REGISTRY_CONFIG="$tmp/helm-registry.json"
mkdir -p "$DOCKER_CONFIG"
printf '{}' > "$DOCKER_CONFIG/config.json"
printf '{}' > "$HELM_REGISTRY_CONFIG"

failed=0
summary="| Artifact | Anonymous pull |
|---|---|"

# split REF into registry host, repository and reference (tag or digest),
# with Docker Hub's implicit registry and library/ namespace filled in.
split_ref() {
  local ref="$1" name reference first rest
  if [[ "$ref" == *@* ]]; then
    name="${ref%@*}"; reference="${ref#*@}"
    name="${name%:*}"   # tag@digest: the digest is what is pulled
  elif [[ "${ref##*/}" == *:* ]]; then
    name="${ref%:*}"; reference="${ref##*:}"
  else
    name="$ref"; reference="latest"
  fi
  first="${name%%/*}"
  if [[ "$name" == */* && ( "$first" == *.* || "$first" == *:* || "$first" == localhost ) ]]; then
    host="$first"; rest="${name#*/}"
  else
    host="registry-1.docker.io"; rest="$name"
    [[ "$rest" == */* ]] || rest="library/$rest"
  fi
  [ "$host" = "docker.io" ] && host="registry-1.docker.io"
  repo="$rest"; tagdig="$reference"
}

# HTTP status of a manifest HEAD, following redirects; $1 = extra header or "".
head_manifest() {
  local auth=()
  [ -n "$1" ] && auth=(-H "$1")
  curl -sS -o /dev/null -D "$tmp/headers" -w '%{http_code}' -I -L --max-time 30 \
    -H "Accept: $accept" "${auth[@]}" "https://$host/v2/$repo/manifests/$tagdig" || echo 000
}

anonymous_token() {
  local challenge realm service scope url
  challenge="$(grep -i '^www-authenticate:' "$tmp/headers" | tail -n1 | tr -d '\r')" || return 1
  realm="$(sed -n -E 's/.*realm="([^"]*)".*/\1/p' <<<"$challenge")"
  service="$(sed -n -E 's/.*service="([^"]*)".*/\1/p' <<<"$challenge")"
  scope="$(sed -n -E 's/.*scope="([^"]*)".*/\1/p' <<<"$challenge")"
  [ -n "$realm" ] || return 1
  [ -n "$scope" ] || scope="repository:$repo:pull"
  url="$realm?scope=$(python3 -c 'import sys,urllib.parse; print(urllib.parse.quote(sys.argv[1], safe=""))' "$scope")"
  [ -n "$service" ] && url="$url&service=$(python3 -c 'import sys,urllib.parse; print(urllib.parse.quote(sys.argv[1], safe=""))' "$service")"
  curl -sS --max-time 30 "$url" | python3 -c 'import json,sys; d=json.load(sys.stdin); print(d.get("token") or d.get("access_token") or "")'
}

check() {
  local ref="$1" code token result try
  split_ref "$ref"
  # Three tries, as in scan-chart-images.sh: a CDN drops a handshake now and
  # then, and a flake is not a finding. A 401/403/404 is never retried.
  for try in 1 2 3; do
    code="$(head_manifest "")"
    if [ "$code" = "401" ]; then
      token="$(anonymous_token || true)"
      if [ -n "$token" ]; then
        code="$(head_manifest "Authorization: Bearer $token")"
      fi
    fi
    case "$code" in 000|5*) [ "$try" -lt 3 ] && { sleep 5; continue; } ;; esac
    break
  done
  case "$code" in
    200) result="ok" ;;
    401|403) result="FAIL: needs credentials (HTTP $code) -- is the package public?" ;;
    404) result="FAIL: not found (HTTP 404)" ;;
    *) result="FAIL: HTTP $code" ;;
  esac
  printf '  %-4s %s\n' "${result%%:*}" "$ref"
  [ "$result" = "ok" ] || { echo "       $result" >&2; failed=1; }
  summary+=$'\n'"| \`$ref\` | $result |"
}

pinned_images() {
  sed -n -E 's/^[[:space:]]*image:[[:space:]]+"?([^"[:space:]]+@sha256:[a-f0-9]{64})"?[[:space:]]*$/\1/p' "$1" | sort -u
}

# image.<component>.repository from a chart's values.yaml.
repository_of() {
  awk -v comp="$2" '
    /^image:/ { in_image = 1; next }
    in_image && /^[^[:space:]#]/ { exit }
    in_image && $0 ~ "^  " comp ":" { in_comp = 1; next }
    in_comp && /^  [^[:space:]]/ { exit }
    in_comp && $1 == "repository:" { gsub(/"/, "", $2); print $2; exit }
  ' "$1"
}

mode="${1:-}"; shift || true
refs=()
case "$mode" in
  images)
    [ "$#" -gt 0 ] || { echo "usage: $0 images REF..." >&2; exit 2; }
    refs=("$@")
    ;;
  values)
    [ "$#" -ge 1 ] || { echo "usage: $0 values VALUES_YAML [REF...]" >&2; exit 2; }
    values="$1"; shift
    mapfile -t refs < <(pinned_images "$values")
    [ "${#refs[@]}" -gt 0 ] || { echo "FAIL: no digest-pinned image in $values" >&2; exit 1; }
    refs+=("$@")
    ;;
  chart)
    [ "$#" -eq 2 ] || { echo "usage: $0 chart OCI_CHART VERSION" >&2; exit 2; }
    chart="$1"; version="$2"
    # SKIP_UNPUBLISHED=1 (the weekly rescan): a version whose chart the
    # registry answers 404 for is not released yet -- VERSION is bumped on
    # main before its tag is pushed -- so it is reported and skipped. A 401 or
    # 403 is never skipped: that is a package a customer cannot read.
    if [ "${SKIP_UNPUBLISHED:-0}" = "1" ]; then
      split_ref "${chart#oci://}:$version"
      code="$(head_manifest "")"
      if [ "$code" = "401" ]; then
        token="$(anonymous_token || true)"
        [ -n "$token" ] && code="$(head_manifest "Authorization: Bearer $token")"
      fi
      if [ "$code" = "404" ]; then
        echo "  skip $chart $version: not published (HTTP 404)"
        exit 0
      fi
    fi
    echo "=== helm pull $chart --version $version (no credentials)"
    if ! helm pull "$chart" --version "$version" --untar --untardir "$tmp/chart" >"$tmp/pull.log" 2>&1; then
      sed 's/^/       /' "$tmp/pull.log" >&2
      echo "  FAIL $chart $version" >&2
      summary+=$'\n'"| \`$chart\` $version | FAIL: helm pull with no credentials |"
      failed=1
    else
      echo "  ok   $chart $version"
      summary+=$'\n'"| \`$chart\` $version | ok |"
      dir="$(find "$tmp/chart" -mindepth 1 -maxdepth 1 -type d | head -n1)"
      app="$(sed -n -E 's/^appVersion:[[:space:]]*"?([^"[:space:]]+)"?.*/\1/p' "$dir/Chart.yaml")"
      mapfile -t refs < <(pinned_images "$dir/values.yaml")
      for comp in controller node; do
        r="$(repository_of "$dir/values.yaml" "$comp")"
        [ -n "$r" ] && [ -n "$app" ] || { echo "FAIL: cannot read image.$comp.repository / appVersion from the pulled chart" >&2; failed=1; continue; }
        refs+=("$r:$app")
      done
    fi
    ;;
  *)
    sed -n '/^# Usage:/,/^# Needs/p' "$0" | sed 's/^# \{0,1\}//' >&2
    exit 2
    ;;
esac

echo "=== ${#refs[@]} image(s), no credentials"
for ref in "${refs[@]}"; do
  check "$ref"
done

echo
echo "$summary"
if [ -n "${GITHUB_STEP_SUMMARY:-}" ]; then
  { echo "### Anonymous pull check (what a customer can pull)"; echo; echo "$summary"; echo; } >> "$GITHUB_STEP_SUMMARY"
fi
exit "$failed"
