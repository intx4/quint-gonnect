#!/bin/sh
# Produces the messages that take more than one run of gonnect-gen and go test.
# check-guide.sh calls it after both have run on every probe. $1 is the root of the
# repository, $2 the work directory. Each scenario writes to a directory of its own
# below $2.
set -eu
repo=$1
work=$2
guide=$work/guide

run() {
	"$@" 2>&1 || echo "exit $?"
}

# The first run of this probe has saved a trace. Now the spec changes on purpose.
cd "$guide/probes/gaps/stale-trace"
sed 's/n + 1/n + 2/' spec.qnt >spec.new
mv spec.new spec.qnt
sh "$guide/generate.sh" .
run go test -count=1 . >test.out

# Another version of quint than the one that generated the code.
mkdir -p "$work/version/bin"
cat >"$work/version/bin/quint" <<EOF
#!/bin/sh
if [ "\$1" = --version ]; then
	echo 9.9.9
	exit
fi
exec "$(command -v quint)" "\$@"
EOF
chmod +x "$work/version/bin/quint"
cd "$guide/probes/gaps/unused-method"
(
	PATH=$work/version/bin:$PATH
	run go test -count=1 -v .
) >"$work/version/test.out"
mkdir "$work/version/smoke"
(cd "$repo" && go build -o "$work/version/smoke/gonnect-smoke" ./cmd/gonnect-smoke)
(
	PATH=$work/version/bin:$PATH
	run gonnect-gen -spec counter.qnt -out "$work/version/gen/counter.go" >"$work/version/gen.out"
	run "$work/version/smoke/gonnect-smoke" >"$work/version/smoke/test.out"
)

# A test binary without source paths, outside of the module.
mkdir "$work/trimpath"
go test -trimpath -c -o "$work/trimpath/x.test" .
cd "$work/trimpath"
run ./x.test >test.out

# The generated package in another module than the test, and an edit of its spec.
mkdir -p "$work/cache/app" "$work/cache/spec"
cd "$work/cache/spec"
cat >go.mod <<EOF
module spec

go 1.27

require github.com/intx4/quint-gonnect v0.0.0

replace github.com/intx4/quint-gonnect => $repo
EOF
cp "$guide/probes/gaps/unused-method/counter.qnt" .
sh "$guide/generate.sh" .
cd "$work/cache/app"
cat >go.mod <<EOF
module app

go 1.27

require (
	github.com/intx4/quint-gonnect v0.0.0
	spec v0.0.0
)

replace (
	github.com/intx4/quint-gonnect => $repo
	spec => ../spec
)
EOF
sed 's#guide/probes/gaps/unused-method/#spec/#' "$guide/probes/gaps/unused-method/x_test.go" >x_test.go
run go test . >first.out
echo '// edited' >>../spec/counter.qnt
{
	run go test .
	run go test -count=1 .
} >test.out

# What plain quint says about a rare observation.
cd "$guide/probes/10-reach/rare"
{
	echo '$ quint run counter.qnt --max-samples 100000 --seed 0x1'
	run quint run counter.qnt --max-samples 100000 --seed 0x1 | grep 'was observed'
} >test.out
