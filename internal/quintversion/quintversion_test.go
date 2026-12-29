package quintversion

import "testing"

func TestSupported(t *testing.T) {
	if _, err := Parse(Supported); err != nil {
		t.Fatal(err)
	}
}

func TestAllows(t *testing.T) {
	for _, tc := range []struct {
		constraint string
		allowed    []string
		refused    []string
	}{
		{"0.35.0", []string{"0.35.0"}, []string{"0.35.1", "0.34.9", "1.35.0", "0.35.10"}},
		{"= 0.35.0", []string{"0.35.0"}, []string{"0.35.1"}},
		{"=0.35.0", []string{"0.35.0"}, []string{"0.35.1"}},
		{"> 0.35.1", []string{"0.35.2", "0.36.0", "1.0.0"}, []string{"0.35.1", "0.35.0", "0.34.9"}},
		{">= 0.35.1", []string{"0.35.1", "0.35.10", "1.0.0"}, []string{"0.35.0"}},
		{"< 0.35.1", []string{"0.35.0", "0.9.9"}, []string{"0.35.1", "0.36.0", "1.0.0"}},
		{"<= 0.35.1", []string{"0.35.1", "0.34.7"}, []string{"0.35.2"}},
		{"0.35.x", []string{"0.35.0", "0.35.12"}, []string{"0.34.9", "0.36.0"}},
		{">= 0.35.x", []string{"0.35.0", "0.36.0"}, []string{"0.34.9"}},
		{"> 0.35.x", []string{"0.36.0", "1.0.0"}, []string{"0.35.0", "0.35.12"}},
		{"<= 0.35.x", []string{"0.35.12", "0.1.0"}, []string{"0.36.0"}},
		{"< 0.39.x", []string{"0.38.9"}, []string{"0.39.0", "0.39.1"}},
		{">= 0.35.x, < 0.39.3", []string{"0.35.0", "0.35.7", "0.38.99", "0.39.2"}, []string{"0.34.9", "0.39.3", "0.40.0"}},
		{">=0.35.0,<0.36.0||0.37.1 || 1.0.x", []string{"0.35.4", "0.37.1", "1.0.8"}, []string{"0.36.0", "0.37.0", "1.1.0"}},
		{"0.35.x", nil, []string{"0.35.0-rc1", "v0.35.0", "0.35", "0.35.x", "0.35.0\nnote", "0.35.99999999999999999999", ""}},
	} {
		c, err := Parse(tc.constraint)
		if err != nil {
			t.Error(err)
			continue
		}
		for _, v := range tc.allowed {
			if !c.Allows(v) {
				t.Errorf("%q refuses %q", tc.constraint, v)
			}
		}
		for _, v := range tc.refused {
			if c.Allows(v) {
				t.Errorf("%q allows %q", tc.constraint, v)
			}
		}
	}
}

func TestParseRejects(t *testing.T) {
	for _, constraint := range []string{
		"", " ", "0.35", "0.x.0", "0.35.X", "x", "0.35.0,", "0.35.0 ||", ", 0.35.0", "== 0.35.0", "=> 0.35.0", "~0.35.0",
		"^0.35.0", ">= 0.35.0 < 0.36.0", "0.35.0 | 0.36.0", "v0.35.0", "0.35.0-rc1", "0.035.0", "-0.35.0", "0.35.99999999999999999999",
	} {
		if c, err := Parse(constraint); err == nil {
			t.Errorf("Parse(%q) = %v, want an error", constraint, c)
		}
	}
}
