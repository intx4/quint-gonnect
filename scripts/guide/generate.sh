#!/bin/sh
# Runs gonnect-gen, which must be on the PATH, in the probe directory $1, and
# writes what it prints to gen.out. A probe can have two extra files: "main" lists
# the specs to generate from, if there are several files, and "flags" holds more
# flags for gonnect-gen.
set -eu
cd "$1"
if [ -f main ]; then
	specs=$(cat main)
else
	specs=$(ls | grep '\.qnt$') || exit 0 # a probe with only a test
fi
flags=
if [ -f flags ]; then
	flags=$(cat flags)
fi
for spec in $specs; do
	status=0
	# shellcheck disable=SC2086 # flags is a list
	gonnect-gen -spec "$spec" $flags 2>&1 || status=$?
	echo "exit $status"
done >gen.out
