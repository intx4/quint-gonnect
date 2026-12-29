#!/bin/sh
# Fails when docs/writing-specs.md quotes a spec, a message or a signature that
# does not exist, or has a broken link to one of its headings. It runs gonnect-gen
# and go test on the small specs in scripts/guide/probes, in a copy of
# scripts/guide outside of the repository, and compares their output with the
# guide. CI does not run it: run it by hand after a change to the guide, the
# generator or a message.
set -eu
cd "$(dirname "$0")/.."
repo=$(pwd -P)

# Other versions print other messages and find other traces.
QUINT_VERSION=0.35.0

for tool in go python3 quint; do
	if ! command -v "$tool" >/dev/null; then
		echo "$tool is not on the PATH" >&2
		exit 1
	fi
done
installed=$(quint --version)
if [ "$installed" != "$QUINT_VERSION" ]; then
	echo "the guide quotes quint $QUINT_VERSION, but quint $installed is installed" >&2
	exit 1
fi

# Settings of the user that would change the output.
unset QUINT_SEED
export GOFLAGS= GOWORK=off

work=$(mktemp -d)
work=$(cd "$work" && pwd -P)
keep=
cleanup() {
	if [ -n "$keep" ]; then
		echo "the output of the probes is in $work" >&2
	else
		rm -rf "$work"
	fi
}
trap cleanup EXIT
trap 'exit 130' INT TERM

mkdir "$work/bin"
go build -o "$work/bin/gonnect-gen" ./cmd/gonnect-gen
PATH=$work/bin:$PATH
export PATH

cp -R scripts/guide "$work/guide"
guide=$work/guide
# Output of a probe that somebody ran by hand must not count.
find "$guide/probes" -depth \( -name '*mbttest' -o -name '*.itf.json' -o -name gen.out -o -name test.out \) \
	-exec rm -rf {} +
(cd "$guide" && go mod edit -replace "github.com/intx4/quint-gonnect=$repo")

echo "== gonnect-gen"
find "$guide/probes" -mindepth 2 -maxdepth 2 -type d -print0 | xargs -0 -n 1 -P 4 sh "$guide/generate.sh"

# Most of these tests fail on purpose, so only the checker judges the output.
echo "== go test"
(cd "$guide" && go test -count=1 -v ./probes/... >test.out 2>&1) || true

echo "== scenarios"
sh "$guide/scenarios.sh" "$repo" "$work"

echo "== check"
if ! python3 -I "$repo/scripts/guide/check.py" "$repo" "$work"; then
	keep=1
	exit 1
fi
