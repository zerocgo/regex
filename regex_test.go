package regex

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	scarf "github.com/ekesti/scarf/runtime"
)

func testLibPath(t testing.TB) string {
	t.Helper()
	if p := os.Getenv("SCARF_TEST_LIB"); p != "" {
		return p
	}
	return filepath.Join("target", "release", scarf.PlatformLibFilename(DefaultLibName))
}

func initDefaultForTest(t testing.TB) {
	t.Helper()
	SetDefaultOptions(scarf.WithPath(testLibPath(t)))
	if err := Init(); err != nil {
		t.Fatalf("Init: %v", err)
	}
}

func TestRegexMatchingAndZeroCopySpans(t *testing.T) {
	initDefaultForTest(t)

	re, err := RegexCompile(`\d+`)
	if err != nil {
		t.Fatalf("RegexCompile: %v", err)
	}
	defer re.Close()

	if got := re.AsStr(); got != `\d+` {
		t.Fatalf("AsStr = %q, want %q", got, `\d+`)
	}

	haystack := []byte("alpha 12 beta 345 gamma 6")
	if !re.IsMatch(haystack) || !re.IsMatchString("alpha 12") {
		t.Fatal("expected IsMatch to succeed")
	}
	if re.IsMatchString("no numbers here") {
		t.Fatal("expected IsMatchString to return false")
	}

	first := re.Find(haystack)
	if first == nil || *first != (MatchSpan{Start: 6, End: 8}) {
		t.Fatalf("Find = %+v, want {6 8}", first)
	}
	second := re.FindAt(haystack, first.End)
	if second == nil || *second != (MatchSpan{Start: 14, End: 17}) {
		t.Fatalf("FindAt = %+v, want {14 17}", second)
	}
	if re.FindAt(haystack, 999) != nil {
		t.Fatal("expected FindAt past end to return nil")
	}

	if got := re.CountMatches(haystack); got != 3 {
		t.Fatalf("CountMatches = %d, want 3", got)
	}
	if got := re.CountMatchesString(string(haystack)); got != 3 {
		t.Fatalf("CountMatchesString = %d, want 3", got)
	}

	wantSpans := []MatchSpan{
		{Start: 6, End: 8},
		{Start: 14, End: 17},
		{Start: 24, End: 25},
	}
	if got := re.FindAll(haystack); !slices.Equal(got, wantSpans) {
		t.Fatalf("FindAll = %+v, want %+v", got, wantSpans)
	}

	// FindAllInto returns typed BufferTooSmall with exact required capacity.
	small := make([]MatchSpan, 2)
	_, err = re.FindAllInto(haystack, small)
	var tooSmall RegexErrorBufferTooSmall
	if !errors.As(err, &tooSmall) || tooSmall.Need != 3 || tooSmall.Got != 2 {
		t.Fatalf("expected RegexErrorBufferTooSmall{Need:3 Got:2}, got %T (%v)", err, err)
	}

	buf := make([]MatchSpan, tooSmall.Need)
	n, err := re.FindAllInto(haystack, buf)
	if err != nil {
		t.Fatalf("FindAllInto: %v", err)
	}
	if n != 3 || !slices.Equal(buf[:n], wantSpans) {
		t.Fatalf("FindAllInto = (%d, %+v), want (3, %+v)", n, buf[:n], wantSpans)
	}

	// String helpers.
	if match, ok := re.FindString("order #404"); !ok || match != "404" {
		t.Fatalf("FindString = (%q, %v), want (\"404\", true)", match, ok)
	}
	if got := re.FindAllString(string(haystack)); !slices.Equal(got, []string{"12", "345", "6"}) {
		t.Fatalf("FindAllString = %v, want [12 345 6]", got)
	}

	// Raw non-UTF-8 bytes work without UTF-8 validation.
	raw := []byte{0xff, 0xfe, '4', '2', 0xff}
	rawSpan := re.Find(raw)
	if rawSpan == nil || *rawSpan != (MatchSpan{Start: 2, End: 4}) {
		t.Fatalf("Find(raw) = %+v, want {2 4}", rawSpan)
	}
}

func TestRegexCapturesReplaceAndErrors(t *testing.T) {
	initDefaultForTest(t)

	re, err := RegexCompile(`(\w+)(?::(\d+))?`)
	if err != nil {
		t.Fatalf("RegexCompile: %v", err)
	}
	defer re.Close()

	capsPtr := re.Captures([]byte("localhost"))
	if capsPtr == nil {
		t.Fatal("expected captures match")
	}
	wantCaps := []CaptureGroup{
		{Start: 0, End: 9, Matched: true},
		{Start: 0, End: 9, Matched: true},
		{Start: 0, End: 0, Matched: false},
	}
	if !slices.Equal(*capsPtr, wantCaps) {
		t.Fatalf("Captures = %+v, want %+v", *capsPtr, wantCaps)
	}

	if re.Captures([]byte("---")) != nil {
		t.Fatal("expected nil captures on mismatch")
	}

	replaced := re.ReplaceAll([]byte("http:80 https:443"), []byte("$1=$2"))
	defer replaced.Close()
	if !bytes.Equal(replaced.Bytes(), []byte("http=80 https=443")) {
		t.Fatalf("ReplaceAll = %q, want %q", replaced.Bytes(), "http=80 https=443")
	}
	if got := re.ReplaceAllString("http:80 https:443", "$1=$2"); got != "http=80 https=443" {
		t.Fatalf("ReplaceAllString = %q, want %q", got, "http=80 https=443")
	}

	// Syntax error.
	_, err = RegexCompile("(")
	var syntaxErr RegexErrorSyntax
	if !errors.As(err, &syntaxErr) {
		t.Fatalf("expected RegexErrorSyntax, got %T (%v)", err, err)
	}

	// CompiledTooBig error.
	_, err = RegexCompile("a{10000000}")
	var tooBig RegexErrorCompiledTooBig
	if !errors.As(err, &tooBig) {
		t.Fatalf("expected RegexErrorCompiledTooBig, got %T (%v)", err, err)
	}
}

func TestRegexSetMultiPattern(t *testing.T) {
	initDefaultForTest(t)

	empty, err := RegexSetCompile(nil)
	if err != nil {
		t.Fatalf("RegexSetCompile(nil): %v", err)
	}
	defer empty.Close()
	if !empty.IsEmpty() || empty.Len() != 0 {
		t.Fatalf("empty set = (isEmpty=%v len=%d), want (true 0)", empty.IsEmpty(), empty.Len())
	}

	set, err := RegexSetCompile([]string{
		`\bERROR\b`,
		`\bWARN\b`,
		`latency=\d+ms`,
		`host=[a-z]+`,
	})
	if err != nil {
		t.Fatalf("RegexSetCompile: %v", err)
	}
	defer set.Close()

	if set.IsEmpty() || set.Len() != 4 {
		t.Fatalf("set = (isEmpty=%v len=%d), want (false 4)", set.IsEmpty(), set.Len())
	}

	line := "ERROR host=web latency=42ms"
	if !set.IsMatchString(line) || !set.IsMatch([]byte(line)) {
		t.Fatal("expected RegexSet match")
	}
	wantIdx := []uint{0, 2, 3}
	if got := set.MatchesString(line); !slices.Equal(got, wantIdx) {
		t.Fatalf("MatchesString = %v, want %v", got, wantIdx)
	}

	small := make([]MatchIndex, 2)
	_, err = set.MatchesInto([]byte(line), small)
	var tooSmall RegexErrorBufferTooSmall
	if !errors.As(err, &tooSmall) || tooSmall.Need != 3 || tooSmall.Got != 2 {
		t.Fatalf("expected RegexErrorBufferTooSmall{Need:3 Got:2}, got %T (%v)", err, err)
	}

	buf := make([]MatchIndex, tooSmall.Need)
	n, err := set.MatchesInto([]byte(line), buf)
	if err != nil {
		t.Fatalf("MatchesInto: %v", err)
	}
	wantMatchIdx := []MatchIndex{{Index: 0}, {Index: 2}, {Index: 3}}
	if n != 3 || !slices.Equal(buf[:n], wantMatchIdx) {
		t.Fatalf("MatchesInto = (%d, %+v), want (3, %+v)", n, buf[:n], wantMatchIdx)
	}
}

func TestFancyRegexLookaroundBackrefAndLimits(t *testing.T) {
	initDefaultForTest(t)

	// Backreference: find repeated words.
	dup, err := FancyRegexCompile(`\b(\w+)\s+\1\b`)
	if err != nil {
		t.Fatalf("FancyRegexCompile: %v", err)
	}
	defer dup.Close()

	if got := dup.AsStr(); got != `\b(\w+)\s+\1\b` {
		t.Fatalf("AsStr = %q, want %q", got, `\b(\w+)\s+\1\b`)
	}

	text := "the the quick brown fox fox"
	matched, err := dup.IsMatch(text)
	if err != nil || !matched {
		t.Fatalf("IsMatch = (%v, %v), want (true, nil)", matched, err)
	}

	first, ok, err := dup.FindString(text)
	if err != nil || !ok || first != "the the" {
		t.Fatalf("FindString = (%q, %v, %v), want (\"the the\", true, nil)", first, ok, err)
	}

	allStr, err := dup.FindAllString(text)
	if err != nil || !slices.Equal(allStr, []string{"the the", "fox fox"}) {
		t.Fatalf("FindAllString = (%v, %v), want ([the the, fox fox], nil)", allStr, err)
	}

	small := make([]MatchSpan, 1)
	_, err = dup.FindAllInto(text, small)
	var tooSmall RegexErrorBufferTooSmall
	if !errors.As(err, &tooSmall) || tooSmall.Need != 2 || tooSmall.Got != 1 {
		t.Fatalf("expected RegexErrorBufferTooSmall{Need:2 Got:1}, got %T (%v)", err, err)
	}

	buf := make([]MatchSpan, tooSmall.Need)
	n, err := dup.FindAllInto(text, buf)
	if err != nil || n != 2 {
		t.Fatalf("FindAllInto = (%d, %v), want (2, nil)", n, err)
	}
	if text[buf[0].Start:buf[0].End] != "the the" || text[buf[1].Start:buf[1].End] != "fox fox" {
		t.Fatalf("unexpected FindAllInto spans: %+v", buf)
	}

	capsPtr, err := dup.Captures(text)
	if err != nil || capsPtr == nil {
		t.Fatalf("Captures = (%v, %v), want match", capsPtr, err)
	}
	if len(*capsPtr) != 2 || text[(*capsPtr)[1].Start:(*capsPtr)[1].End] != "the" {
		t.Fatalf("unexpected Captures: %+v", *capsPtr)
	}

	deduped, err := dup.ReplaceAll(text, "$1")
	if err != nil || deduped != "the quick brown fox" {
		t.Fatalf("ReplaceAll = (%q, %v), want (\"the quick brown fox\", nil)", deduped, err)
	}

	// Positive lookbehind + positive lookahead.
	price, err := FancyRegexCompile(`(?<=\$)\d+(?=\.\d{2})`)
	if err != nil {
		t.Fatalf("FancyRegexCompile lookaround: %v", err)
	}
	defer price.Close()

	val, ok, err := price.FindString("total: $42.99 (tax $3.50)")
	if err != nil || !ok || val != "42" {
		t.Fatalf("lookaround FindString = (%q, %v, %v), want (\"42\", true, nil)", val, ok, err)
	}

	// Negative lookahead.
	neg, err := FancyRegexCompile(`foo(?!bar)`)
	if err != nil {
		t.Fatalf("FancyRegexCompile negative lookahead: %v", err)
	}
	defer neg.Close()
	if m, err := neg.IsMatch("foobar"); err != nil || m {
		t.Fatalf("neg.IsMatch(foobar) = (%v, %v), want (false, nil)", m, err)
	}
	if m, err := neg.IsMatch("foobaz"); err != nil || !m {
		t.Fatalf("neg.IsMatch(foobaz) = (%v, %v), want (true, nil)", m, err)
	}

	// Backtrack limit produces typed RegexErrorRuntime (lookahead inside repetition forces backtracking VM).
	evil, err := FancyRegexCompileWithLimit(`(a+(?=a))+b`, 50)
	if err != nil {
		t.Fatalf("FancyRegexCompileWithLimit: %v", err)
	}
	defer evil.Close()

	_, err = evil.IsMatch(strings.Repeat("a", 30) + "c")
	var runtimeErr RegexErrorRuntime
	if !errors.As(err, &runtimeErr) {
		t.Fatalf("expected RegexErrorRuntime on backtrack limit, got %T (%v)", err, err)
	}
	_, err = evil.ReplaceAll(strings.Repeat("a", 30)+"c", "x")
	if !errors.As(err, &runtimeErr) {
		t.Fatalf("expected RegexErrorRuntime from ReplaceAll on backtrack limit, got %T (%v)", err, err)
	}

	// Syntax error produces typed RegexErrorSyntax.
	_, err = FancyRegexCompile("(unclosed")
	var syntaxErr RegexErrorSyntax
	if !errors.As(err, &syntaxErr) {
		t.Fatalf("expected RegexErrorSyntax, got %T (%v)", err, err)
	}
}
