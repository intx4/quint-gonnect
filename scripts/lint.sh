#!/bin/sh
# Runs go vet and golangci-lint on every module with the Go version of go.mod,
# whatever Go is installed. CI runs this script too.
# "scripts/lint.sh install" only installs the linter.
set -eu
cd "$(dirname "$0")/.."

GOLANGCI_LINT_VERSION=v2.16.0

go_version=$(awk '$1 == "go" { print $2; exit }' go.mod)
# Toolchain names carry a patch number: "go 1.27" means go1.27.0.
case $go_version in
*.*.* | *rc*) ;;
*) go_version=$go_version.0 ;;
esac
GOTOOLCHAIN=go$go_version
export GOTOOLCHAIN

# A linter built with an older Go refuses newer modules, so build it here.
bin=${LINT_BIN_DIR:-$PWD/.bin}/$GOLANGCI_LINT_VERSION-$GOTOOLCHAIN
lint=$bin/golangci-lint
if [ ! -x "$lint" ]; then
	GOBIN=$bin go install "github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$GOLANGCI_LINT_VERSION"
fi

go version
"$lint" version
if [ "${1:-}" = install ]; then
	exit 0
fi

# An example with a module of its own needs an entry here.
status=0
for module in . examples/mongolock; do
	echo "== go vet: $module"
	(cd "$module" && go vet ./...) || status=1
	echo "== golangci-lint: $module"
	(cd "$module" && "$lint" run ./...) || status=1
done
exit "$status"
