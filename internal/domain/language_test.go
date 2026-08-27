package domain

import (
	"errors"
	"testing"
)

func TestCountWords(t *testing.T) {
	cases := []struct {
		name  string
		text  string
		lang  string
		want  int64
	}{
		{"english words", "the quick brown fox", "en", 4},
		{"english empty", "", "en", 0},
		{"english punctuation", "hello, world!", "en", 2},
		{"chinese runes", "今天天气很好", "zh", 6},
		{"chinese with latin", "hello 世界 world", "zh", 4},
		{"japanese kana", "こんにちは世界", "ja", 7},
		{"korean hangul", "안녕하세요", "ko", 5},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := CountWordsByLanguage(tc.text, tc.lang); got != tc.want {
				t.Errorf("CountWordsByLanguage(%q, %q)=%d want %d", tc.text, tc.lang, got, tc.want)
			}
		})
	}
}

func TestLanguageSupported(t *testing.T) {
	for _, code := range []string{"en", "zh", "ja", "ko", "fr", "de", "es", "ru", "ar", "pt"} {
		if !LanguageSupported(code) {
			t.Errorf("LanguageSupported(%q) should be true", code)
		}
	}
	if LanguageSupported("xx") {
		t.Error("LanguageSupported(xx) should be false")
	}
}

func TestLanguagePairValidate(t *testing.T) {
	if err := (LanguagePair{Source: "en", Target: "zh"}).Validate(); err != nil {
		t.Errorf("valid pair should pass: %v", err)
	}
	if err := (LanguagePair{Source: "en", Target: "en"}).Validate(); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("same language should be ErrInvalidInput, got %v", err)
	}
	if err := (LanguagePair{Source: "xx", Target: "zh"}).Validate(); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("unknown source should be ErrInvalidInput, got %v", err)
	}
}

func TestNormalizeLanguage(t *testing.T) {
	if NormalizeLanguage("  EN ") != "en" {
		t.Errorf("NormalizeLanguage should lowercase and trim, got %q", NormalizeLanguage("  EN "))
	}
}
