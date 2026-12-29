package gen

import (
	"strings"
	"testing"
)

func TestTarget(t *testing.T) {
	for _, tc := range []struct{ spec, out, pkg, wantFile, wantName, wantErr string }{
		{spec: "mongolock.qnt", wantFile: "mongolockmbttest/mongolock_gonnect.go", wantName: "mongolockmbttest"},
		{spec: "specs/Job-Queue_v2.1.qnt", wantFile: "jobqueuev21mbttest/jobqueuev21_gonnect.go", wantName: "jobqueuev21mbttest"},
		{spec: "2pc.qnt", wantErr: `"2pcmbttest" is not a valid Go package name; choose one with -package`},
		{spec: "2pc.qnt", pkg: "commit", wantFile: "commit/2pc_gonnect.go", wantName: "commit"},
		{spec: "_-.qnt", wantErr: `the spec name "_-" has no letters`},
		{spec: "caffè.qnt", wantErr: `the spec name "caffè" contains 'è'`},
		{spec: "caffè.qnt", out: "bar/x.go", wantFile: "bar/x.go", wantName: "bar"},
		{spec: "a.qnt", out: "my-dir/x.go", wantErr: `"my-dir" is not a valid Go package name`},
		{spec: "a.qnt", out: "my-dir/x.go", pkg: "mine", wantFile: "my-dir/x.go", wantName: "mine"},
		{spec: "a.qnt", pkg: "func", wantErr: `"func" is not a valid Go package name`},
	} {
		file, name, err := Target(tc.spec, tc.out, tc.pkg)
		if tc.wantErr != "" {
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("%+v: got error %v", tc, err)
			}
		} else if err != nil || file != tc.wantFile || name != tc.wantName {
			t.Errorf("%+v: got %q, %q, %v", tc, file, name, err)
		}
	}
}
