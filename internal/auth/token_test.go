package auth

import "testing"

func TestHashTokenDeterministic(t *testing.T) {
	if HashToken("abc") != HashToken("abc") {
		t.Fatal("hash should be deterministic")
	}
	if HashToken("abc") == HashToken("abd") {
		t.Fatal("different tokens should hash differently")
	}
}

func TestConstantTimeTokenEqual(t *testing.T) {
	if err := ConstantTimeTokenEqual("deadbeef", "deadbeef"); err != nil {
		t.Fatalf("equal digests should match: %v", err)
	}
	if err := ConstantTimeTokenEqual("deadbeef", "deadbeee"); err == nil {
		t.Fatal("different digests should mismatch")
	}
	if err := ConstantTimeTokenEqual("deadbeef", "deadbee"); err == nil {
		t.Fatal("different lengths should mismatch")
	}
}

func TestParseBearer(t *testing.T) {
	cases := []struct {
		header string
		want   string
		ok     bool
	}{
		{"Bearer token123", "token123", true},
		{"bearer token123", "token123", true},
		{"Basic token123", "", false},
		{"", "", false},
		{"Bearer", "", false},
		{"Bearer token with space", "", false},
	}
	for _, tc := range cases {
		got, err := ParseBearer(tc.header)
		if tc.ok && err != nil {
			t.Errorf("ParseBearer(%q) unexpected error: %v", tc.header, err)
		}
		if !tc.ok && err == nil {
			t.Errorf("ParseBearer(%q) expected error", tc.header)
		}
		if got != tc.want {
			t.Errorf("ParseBearer(%q)=%q want %q", tc.header, got, tc.want)
		}
	}
}
