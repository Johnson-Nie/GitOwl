#!/bin/sh
# Updates mygo.json version, commits the change, and creates a release tag.
#
# Usage:
#   ./scripts/release.sh <version> [--push]
#
# Examples:
#   ./scripts/release.sh 1.0.3
#   ./scripts/release.sh v1.0.3 --push
set -eu

cd "$(dirname "$0")/.."

if [ $# -lt 1 ]; then
  echo "Usage: $0 <version> [--push]" >&2
  exit 1
fi

raw_version="$1"
version="${raw_version#v}"
tag="v${version}"
push=false

if [ "${2:-}" = "--push" ]; then
  push=true
fi

# Basic semver validation (X.Y.Z, optional -prerelease).
case "$version" in
  [0-9]*.[0-9]*.[0-9]*) ;;
  *)
    echo "Error: invalid version '$raw_version' (expected e.g. 1.0.3 or v1.0.3)" >&2
    exit 1
    ;;
esac

# Ensure working tree is clean.
if [ -n "$(git status --porcelain)" ]; then
  echo "Error: working tree is not clean. Commit or stash your changes first." >&2
  exit 1
fi

# Ensure tag does not already exist.
if git rev-parse "$tag" >/dev/null 2>&1; then
  echo "Error: tag '$tag' already exists." >&2
  exit 1
fi

# Update version in mygo.json.
python3 - "$version" <<'EOF'
import json, sys
version = sys.argv[1]
with open("mygo.json") as f:
    data = json.load(f)
data["version"] = version
with open("mygo.json", "w") as f:
    json.dump(data, f, indent=2)
    f.write("\n")
EOF

git add mygo.json
git commit -m "chore: release ${tag}"
git tag -a "${tag}" -m "${tag}"

echo "Updated mygo.json to ${version}, committed, and created tag ${tag}."

if [ "$push" = true ]; then
  git push origin HEAD
  git push origin "${tag}"
  echo "Pushed commit and tag ${tag} to origin."
else
  echo "Next step: git push origin HEAD && git push origin ${tag}"
fi
