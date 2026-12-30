package version

import "testing"

func TestSatisfies(t *testing.T) {
	cases := []struct {
		v, c string
		want bool
	}{
		{"0.4.0-dev", ">=0.4,<0.5", true},
		{"0.4.7", ">=0.4,<0.5", true},
		{"0.5.0", ">=0.4,<0.5", false},
		{"0.3.9", ">=0.4", false},
		{"1.0.0", "=1.0", true},
		{"1.0.1", "==1.0.0", false},
		{"1.2.0", "", true},
	}
	for _, tc := range cases {
		got, err := Satisfies(tc.v, tc.c)
		if err != nil {
			t.Fatalf("%s %s: %v", tc.v, tc.c, err)
		}
		if got != tc.want {
			t.Errorf("Satisfies(%q, %q) = %v, want %v", tc.v, tc.c, got, tc.want)
		}
	}
	if _, err := Satisfies("0.4.0", ">=x"); err == nil {
		t.Error("invalid constraint accepted")
	}
}
