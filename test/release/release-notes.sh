#!/usr/bin/env bash
# Copyright (c) 2026 Qumulo, Inc. All rights reserved.
# Use of this software is governed by the Qumulo CSI Driver License
# found in the LICENSE file at the root of this repository.
# SPDX-License-Identifier: LicenseRef-Qumulo-CSI-Driver-License

# Prints the release notes for one version: its section of CHANGELOG.md,
# without the version heading, ready for a GitHub Release body.
#
# Refuses (exit 1, nothing printed) when the section is missing, still marked
# "unreleased" or undated, or has no content. The release workflow runs this
# before it builds anything, so a version cannot be published without a dated
# CHANGELOG section, and the GitHub Release it creates always carries the
# same text as CHANGELOG.md.
#
# Why: 0.1.1, 0.1.2 and 0.1.3 were published while CHANGELOG.md still called
# them "unreleased", and the only GitHub Release was written by hand with one
# of three changes in it.
#
# Usage: test/release/release-notes.sh VERSION [CHANGELOG.md]
set -euo pipefail

version="${1:?usage: $0 VERSION [CHANGELOG.md]}"
changelog="${2:-$(cd "$(dirname "$0")/../.." && pwd)/CHANGELOG.md}"

heading="$(grep -nE "^## \[${version//./\\.}\]" "$changelog" | head -n1 || true)"
if [ -z "$heading" ]; then
  echo "CHANGELOG.md has no section for ${version}: add '## [${version}] - YYYY-MM-DD'" >&2
  exit 1
fi
line="${heading%%:*}"
title="${heading#*:}"
if ! [[ "$title" =~ ^"## ["${version}"] - "[0-9]{4}-[0-9]{2}-[0-9]{2}[[:space:]]*$ ]]; then
  echo "CHANGELOG.md section for ${version} is not dated: '${title}'" >&2
  echo "Set it to '## [${version}] - YYYY-MM-DD', the release day, in the release pull request." >&2
  exit 1
fi

# From the line after the heading to the line before the next version heading,
# with HTML comments and leading/trailing blank lines dropped.
notes="$(awk -v start="$line" '
  NR <= start { next }
  /^## \[/ { exit }
  { print }
' "$changelog" | sed '/<!--/,/-->/d' | sed -e :a -e '/^\n*$/{$d;N;ba' -e '}' | sed '/./,$!d')"

if [ -z "$(printf '%s' "$notes" | tr -d '[:space:]')" ]; then
  echo "CHANGELOG.md section for ${version} is empty" >&2
  exit 1
fi
printf '%s\n' "$notes"
