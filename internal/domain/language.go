package domain

import (
	"fmt"
	"strings"
	"unicode"
)

// Language carries the canonical code and display name of a language. Codes are
// normalized to a two-letter lowercase form for stable matching.
type Language struct {
	Code string
	Name string
}

// knownLanguages is the supported set of source/target languages for this
// release. The set is deliberately small to keep validation deterministic.
var knownLanguages = []Language{
	{Code: "en", Name: "English"},
	{Code: "zh", Name: "Chinese"},
	{Code: "ja", Name: "Japanese"},
	{Code: "ko", Name: "Korean"},
	{Code: "fr", Name: "French"},
	{Code: "de", Name: "German"},
	{Code: "es", Name: "Spanish"},
	{Code: "ru", Name: "Russian"},
	{Code: "ar", Name: "Arabic"},
	{Code: "pt", Name: "Portuguese"},
}

// LanguageSupported reports whether a language code is in the supported set.
func LanguageSupported(code string) bool {
	code = strings.ToLower(strings.TrimSpace(code))
	for _, lang := range knownLanguages {
		if lang.Code == code {
			return true
		}
	}
	return false
}

// NormalizeLanguage lowercases and trims a language code.
func NormalizeLanguage(code string) string {
	return strings.ToLower(strings.TrimSpace(code))
}

// CountWords counts whitespace-separated tokens in a text. It is intentionally
// simple and deterministic so that word counts are reproducible across runs and
// languages, which matters for capacity and billing boundaries.
func CountWords(text string) int64 {
	fields := strings.Fields(text)
	return int64(len(fields))
}

// CountWordsByLanguage counts words in a text, treating CJK scripts as one word
// per rune cluster boundary heuristics. For determinism it falls back to
// whitespace splitting for non-CJK text and adds CJK rune counting on top.
func CountWordsByLanguage(text string, langCode string) int64 {
	code := NormalizeLanguage(langCode)
	switch code {
	case "zh", "ja", "ko":
		return countCJK(text)
	default:
		return CountWords(text)
	}
}

// countCJK counts CJK ideographs and kana as individual units, while still
// counting contiguous Latin word runs as single words. This yields a stable
// word count for Chinese/Japanese/Korean source text.
func countCJK(text string) int64 {
	var total int64
	inLatin := false
	for _, r := range text {
		if unicode.Is(unicode.Han, r) || unicode.Is(unicode.Hiragana, r) ||
			unicode.Is(unicode.Katakana, r) || unicode.Is(unicode.Hangul, r) {
			if inLatin {
				inLatin = false
			}
			total++
			continue
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			if !inLatin {
				total++
				inLatin = true
			}
			continue
		}
		inLatin = false
	}
	return total
}

// LanguagePair describes a source/target combination and validates it.
type LanguagePair struct {
	Source string
	Target string
}

// Validate checks the pair is well-formed and supported.
func (p LanguagePair) Validate() error {
	if !LanguageSupported(p.Source) {
		return fmt.Errorf("%w: unsupported source language %q", ErrInvalidInput, p.Source)
	}
	if !LanguageSupported(p.Target) {
		return fmt.Errorf("%w: unsupported target language %q", ErrInvalidInput, p.Target)
	}
	if NormalizeLanguage(p.Source) == NormalizeLanguage(p.Target) {
		return fmt.Errorf("%w: source and target languages must differ", ErrInvalidInput)
	}
	return nil
}
