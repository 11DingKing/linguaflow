package config

import "testing"

func TestDefaultConfigValid(t *testing.T) {
	cfg := Default()
	if err := cfg.Validate(); err != nil {
		t.Fatalf("default config should be valid: %v", err)
	}
	if cfg.Addr != ":8080" {
		t.Errorf("unexpected default addr %q", cfg.Addr)
	}
}

func TestValidateRejectsBadTTL(t *testing.T) {
	cfg := Default()
	cfg.TokenTTL = 0
	if err := cfg.Validate(); err == nil {
		t.Fatal("zero ttl should be invalid")
	}
}

func TestValidateRejectsBadLogLevel(t *testing.T) {
	cfg := Default()
	cfg.LogLevel = "loud"
	if err := cfg.Validate(); err == nil {
		t.Fatal("unknown log level should be invalid")
	}
}

func TestParsePositiveInt(t *testing.T) {
	if v, err := ParsePositiveInt("n", "", 7); err != nil || v != 7 {
		t.Fatalf("fallback: got %d, %v", v, err)
	}
	if v, err := ParsePositiveInt("n", "12", 7); err != nil || v != 12 {
		t.Fatalf("parsed: got %d, %v", v, err)
	}
	if _, err := ParsePositiveInt("n", "-1", 7); err == nil {
		t.Fatal("negative should fail")
	}
	if _, err := ParsePositiveInt("n", "abc", 7); err == nil {
		t.Fatal("non-numeric should fail")
	}
}
