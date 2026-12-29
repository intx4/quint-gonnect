#!/bin/sh
# Fails when a committed *_gonnect.go file is not what gonnect-gen produces
# today. Regenerates in place, so run it on a clean working tree. CI runs it too.
# Run it locally after a change to the generator or to an example. An example
# with a module of its own needs a line of its own below.
set -eu
cd "$(dirname "$0")/.."

go generate ./...
(cd examples/mongolock && go generate ./...)

new=$(git ls-files --others --exclude-standard -- '*_gonnect.go')
if [ -n "$new" ]; then
	echo "generated files that are not committed:" >&2
	echo "$new" >&2
	exit 1
fi

# The recorded quint version is not a reason to call the code stale.
if ! git diff --exit-code -I 'Quint: +".*"' -- '*_gonnect.go'; then
	echo "generated code is stale: commit the result of go generate" >&2
	exit 1
fi
