package driver

import "testing"

func TestNormalizeMouseButton(t *testing.T) {
	cases := []struct {
		in      MouseButton
		want    string
		wantErr bool
	}{
		{MouseLeft, "left", false},
		{"", "left", false},
		{MouseRight, "right", false},
		{MouseMiddle, "center", false},
		{"middle", "center", false},
		{"nope", "", true},
	}
	for _, tc := range cases {
		got, err := NormalizeMouseButton(tc.in)
		if tc.wantErr {
			if err == nil {
				t.Fatalf("expected error for %q", tc.in)
			}
			continue
		}
		if err != nil {
			t.Fatalf("unexpected error for %q: %v", tc.in, err)
		}
		if got != tc.want {
			t.Fatalf("NormalizeMouseButton(%q)=%q want %q", tc.in, got, tc.want)
		}
	}
}
