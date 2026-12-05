package regex

import (
	"bytes"
	"regexp"
	"testing"
)

func buildBenchLogHaystack() []byte {
	line := []byte("2026-12-05T14:22:19Z INFO service=api-gateway user=alice@example.com latency_ms=14.2 status=200 path=/v1/items/48291\n")
	return bytes.Repeat(line, 560) // ~64 KB
}

const benchEmailPattern = `[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}`

func BenchmarkRegexIsMatch64KB(b *testing.B) {
	initTestLib(b)
	haystack := buildBenchLogHaystack()
	re, err := RegexCompile(`ERROR\s+status=5\d\d`)
	if err != nil {
		b.Fatalf("RegexCompile: %v", err)
	}
	defer re.Close()

	b.SetBytes(int64(len(haystack)))
	b.ResetTimer()
	for b.Loop() {
		_ = re.IsMatch(haystack)
	}
}

func BenchmarkStdlibRegexpIsMatch64KB(b *testing.B) {
	haystack := buildBenchLogHaystack()
	re := regexp.MustCompile(`ERROR\s+status=5\d\d`)
	b.SetBytes(int64(len(haystack)))
	b.ResetTimer()
	for b.Loop() {
		_ = re.Match(haystack)
	}
}

func BenchmarkRegexFindAllInto64KB(b *testing.B) {
	initTestLib(b)
	haystack := buildBenchLogHaystack()
	re, err := RegexCompile(benchEmailPattern)
	if err != nil {
		b.Fatalf("RegexCompile: %v", err)
	}
	defer re.Close()

	out := make([]MatchSpan, 1024)
	b.SetBytes(int64(len(haystack)))
	b.ResetTimer()
	for b.Loop() {
		if _, err := re.FindAllInto(haystack, out); err != nil {
			b.Fatalf("FindAllInto: %v", err)
		}
	}
}

func BenchmarkStdlibRegexpFindAll64KB(b *testing.B) {
	haystack := buildBenchLogHaystack()
	re := regexp.MustCompile(benchEmailPattern)
	b.SetBytes(int64(len(haystack)))
	b.ResetTimer()
	for b.Loop() {
		_ = re.FindAllIndex(haystack, -1)
	}
}

func BenchmarkRegexReplaceAll64KB(b *testing.B) {
	initTestLib(b)
	haystack := buildBenchLogHaystack()
	re, err := RegexCompile(benchEmailPattern)
	if err != nil {
		b.Fatalf("RegexCompile: %v", err)
	}
	defer re.Close()

	repl := []byte("[redacted]")
	b.SetBytes(int64(len(haystack)))
	b.ResetTimer()
	for b.Loop() {
		ob := re.ReplaceAll(haystack, repl)
		ob.Close()
	}
}

func BenchmarkStdlibRegexpReplaceAll64KB(b *testing.B) {
	haystack := buildBenchLogHaystack()
	re := regexp.MustCompile(benchEmailPattern)
	repl := []byte("[redacted]")
	b.SetBytes(int64(len(haystack)))
	b.ResetTimer()
	for b.Loop() {
		_ = re.ReplaceAll(haystack, repl)
	}
}

func BenchmarkAhoCorasickFindAllInto64KB(b *testing.B) {
	initTestLib(b)
	haystack := buildBenchLogHaystack()
	ac, err := AhoCorasickCompile([]string{
		"api-gateway", "status=500", "status=502", "timeout",
		"latency_ms=", "unauthorized", "rate_limit", "deadlock",
	})
	if err != nil {
		b.Fatalf("AhoCorasickCompile: %v", err)
	}
	defer ac.Close()

	out := make([]AcMatch, 2048)
	b.SetBytes(int64(len(haystack)))
	b.ResetTimer()
	for b.Loop() {
		if _, err := ac.FindAllInto(haystack, out); err != nil {
			b.Fatalf("FindAllInto: %v", err)
		}
	}
}

func BenchmarkFancyRegexLookaround(b *testing.B) {
	initTestLib(b)
	re, err := FancyRegexCompile(`\b(\w+)\s+\1\b`)
	if err != nil {
		b.Fatalf("FancyRegexCompile: %v", err)
	}
	defer re.Close()

	text := "the quick brown fox jumped over over the lazy dog and ran ran away"
	out := make([]MatchSpan, 16)
	b.ResetTimer()
	for b.Loop() {
		if _, err := re.FindAllInto(text, out); err != nil {
			b.Fatalf("FindAllInto: %v", err)
		}
	}
}
