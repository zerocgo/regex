package regex

import (
	"bytes"
	"errors"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"

	scarf "github.com/ekesti/scarf/runtime"
)

func initTestLib(t testing.TB) {
	t.Helper()
	if p := os.Getenv("SCARF_TEST_LIB"); p != "" {
		SetDefaultOptions(scarf.WithPath(p))
		if err := Init(); err != nil {
			t.Fatalf("Init(%q): %v", p, err)
		}
		return
	}
	if err := Init(); err != nil {
		if os.Getenv("SCARF_REQUIRE_EMBEDDED") != "" {
			t.Fatalf("Init (embedded required): %v", err)
		}
		t.Skipf("native library not embedded and SCARF_TEST_LIB not set: %v", err)
	}
}

func TestRegexMatchingAndZeroCopySpans(t *testing.T) {
	initTestLib(t)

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
	initTestLib(t)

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
	initTestLib(t)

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
	initTestLib(t)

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

func TestRegexOptionsNamedCapturesAndSplit(t *testing.T) {
	initTestLib(t)

	opts := DefaultRegexOptions()
	opts.CaseInsensitive = true
	opts.MultiLine = true
	opts.IgnoreWhitespace = true

	re, err := RegexCompileWithOptions(`
		^
		(?P<key>[a-z]+)  # key
		\s*=\s*
		(?P<val>[^\s]+)  # value
		(?:\s+\#(?P<comment>.*))?
		$
	`, opts)
	if err != nil {
		t.Fatalf("RegexCompileWithOptions: %v", err)
	}
	defer re.Close()

	wantNames := []string{"", "key", "val", "comment"}
	if got := re.CaptureNames(); !slices.Equal(got, wantNames) {
		t.Fatalf("CaptureNames = %v, want %v", got, wantNames)
	}

	input := "header\nHOST = example.com\nPORT = 8080 # http"
	namedPtr := re.NamedCaptures([]byte(input))
	if namedPtr == nil {
		t.Fatal("expected NamedCaptures match")
	}
	wantNamed := []NamedCapture{
		{Name: "key", Start: 7, End: 11},
		{Name: "val", Start: 14, End: 25},
	}
	if !slices.Equal(*namedPtr, wantNamed) {
		t.Fatalf("NamedCaptures = %+v, want %+v", *namedPtr, wantNamed)
	}

	gotMap := re.NamedCapturesMap(input)
	wantMap := map[string]string{"key": "HOST", "val": "example.com"}
	if !maps.Equal(gotMap, wantMap) {
		t.Fatalf("NamedCapturesMap = %v, want %v", gotMap, wantMap)
	}
	if re.NamedCapturesMap("no match here") != nil {
		t.Fatal("expected nil NamedCapturesMap on mismatch")
	}

	// DotMatchesNewLine + SwapGreed.
	dotOpts := DefaultRegexOptions()
	dotOpts.DotMatchesNewLine = true
	dotOpts.SwapGreed = true
	dot, err := RegexCompileWithOptions(`a.+b`, dotOpts)
	if err != nil {
		t.Fatalf("RegexCompileWithOptions(dot): %v", err)
	}
	defer dot.Close()
	if m, ok := dot.FindString("a\nb\nb"); !ok || m != "a\nb" {
		t.Fatalf("dot.FindString = (%q, %v), want (\"a\\nb\", true)", m, ok)
	}

	// SizeLimit produces typed RegexErrorCompiledTooBig.
	smallOpts := DefaultRegexOptions()
	smallOpts.SizeLimit = 16
	_, err = RegexCompileWithOptions(`\w{100}`, smallOpts)
	var tooBig RegexErrorCompiledTooBig
	if !errors.As(err, &tooBig) {
		t.Fatalf("expected RegexErrorCompiledTooBig for small SizeLimit, got %T (%v)", err, err)
	}

	// SplitSpans & SplitString.
	sep, err := RegexCompile(`,\s*`)
	if err != nil {
		t.Fatalf("RegexCompile(sep): %v", err)
	}
	defer sep.Close()

	wantSpans := []MatchSpan{
		{Start: 0, End: 1},
		{Start: 3, End: 4},
		{Start: 5, End: 6},
	}
	if got := sep.SplitSpans([]byte("a, b,c")); !slices.Equal(got, wantSpans) {
		t.Fatalf("SplitSpans = %+v, want %+v", got, wantSpans)
	}
	if got := sep.SplitString("a, b,c"); !slices.Equal(got, []string{"a", "b", "c"}) {
		t.Fatalf("SplitString = %v, want [a b c]", got)
	}
	if got := sep.SplitString(",x,"); !slices.Equal(got, []string{"", "x", ""}) {
		t.Fatalf("SplitString(,x,) = %q, want [\"\" \"x\" \"\"]", got)
	}
	if got := sep.SplitString(""); !slices.Equal(got, []string{""}) {
		t.Fatalf("SplitString(\"\") = %q, want [\"\"]", got)
	}
}

func TestFancyRegexNamedCaptures(t *testing.T) {
	initTestLib(t)

	re, err := FancyRegexCompile(`(?P<word>\w+)\s+(?P=word)(?::(?P<count>\d+))?`)
	if err != nil {
		t.Fatalf("FancyRegexCompile: %v", err)
	}
	defer re.Close()

	wantNames := []string{"", "word", "count"}
	if got := re.CaptureNames(); !slices.Equal(got, wantNames) {
		t.Fatalf("CaptureNames = %v, want %v", got, wantNames)
	}

	capsPtr, err := re.NamedCaptures("echo echo:42")
	if err != nil || capsPtr == nil {
		t.Fatalf("NamedCaptures = (%v, %v), want match", capsPtr, err)
	}
	wantCaps := []NamedCapture{
		{Name: "word", Start: 0, End: 4},
		{Name: "count", Start: 10, End: 12},
	}
	if !slices.Equal(*capsPtr, wantCaps) {
		t.Fatalf("NamedCaptures = %+v, want %+v", *capsPtr, wantCaps)
	}

	gotMap, err := re.NamedCapturesMap("echo echo!")
	if err != nil {
		t.Fatalf("NamedCapturesMap: %v", err)
	}
	if !maps.Equal(gotMap, map[string]string{"word": "echo"}) {
		t.Fatalf("NamedCapturesMap = %v, want map[word:echo]", gotMap)
	}

	noMatch, err := re.NamedCapturesMap("distinct words")
	if err != nil || noMatch != nil {
		t.Fatalf("NamedCapturesMap mismatch = (%v, %v), want (nil, nil)", noMatch, err)
	}
}

func TestAhoCorasickMultiLiteral(t *testing.T) {
	initTestLib(t)

	ac, err := AhoCorasickCompile([]string{"apple", "banana", "pear"})
	if err != nil {
		t.Fatalf("AhoCorasickCompile: %v", err)
	}
	defer ac.Close()

	haystack := []byte("apple + banana + pear")
	if !ac.IsMatch(haystack) || !ac.IsMatchString("ripe banana") {
		t.Fatal("expected AhoCorasick match")
	}
	if ac.IsMatchString("mango") {
		t.Fatal("expected AhoCorasick mismatch")
	}

	first := ac.Find(haystack)
	if first == nil || *first != (AcMatch{Pattern: 0, Start: 0, End: 5}) {
		t.Fatalf("Find = %+v, want {Pattern:0 Start:0 End:5}", first)
	}

	wantAll := []AcMatch{
		{Pattern: 0, Start: 0, End: 5},
		{Pattern: 1, Start: 8, End: 14},
		{Pattern: 2, Start: 17, End: 21},
	}
	if got := ac.FindAll(haystack); !slices.Equal(got, wantAll) {
		t.Fatalf("FindAll = %+v, want %+v", got, wantAll)
	}

	// Zero-copy batch scan into caller-owned slice with BufferTooSmall reporting.
	small := make([]AcMatch, 2)
	_, err = ac.FindAllInto(haystack, small)
	var tooSmall RegexErrorBufferTooSmall
	if !errors.As(err, &tooSmall) || tooSmall.Need != 3 || tooSmall.Got != 2 {
		t.Fatalf("expected RegexErrorBufferTooSmall{Need:3 Got:2}, got %T (%v)", err, err)
	}

	buf := make([]AcMatch, tooSmall.Need)
	n, err := ac.FindAllInto(haystack, buf)
	if err != nil || n != 3 || !slices.Equal(buf[:n], wantAll) {
		t.Fatalf("FindAllInto = (%d, %+v, %v), want (3, %+v, nil)", n, buf[:n], err, wantAll)
	}

	// Case-insensitive + LeftmostLongest vs LeftmostFirst.
	longestOpts := DefaultAhoCorasickOptions()
	longestOpts.AsciiCaseInsensitive = true
	longestOpts.MatchKind = MatchKindLeftmostLongest
	longest, err := AhoCorasickCompileWithOptions([]string{"foo", "foobar"}, longestOpts)
	if err != nil {
		t.Fatalf("AhoCorasickCompileWithOptions(longest): %v", err)
	}
	defer longest.Close()

	if m := longest.Find([]byte("FOOBAR")); m == nil || *m != (AcMatch{Pattern: 1, Start: 0, End: 6}) {
		t.Fatalf("LeftmostLongest Find = %+v, want {Pattern:1 Start:0 End:6}", m)
	}

	firstOpts := AhoCorasickOptions{
		AsciiCaseInsensitive: true,
		MatchKind:            MatchKindLeftmostFirst,
	}
	leftFirst, err := AhoCorasickCompileWithOptions([]string{"foo", "foobar"}, firstOpts)
	if err != nil {
		t.Fatalf("AhoCorasickCompileWithOptions(first): %v", err)
	}
	defer leftFirst.Close()

	if m := leftFirst.Find([]byte("FOOBAR")); m == nil || *m != (AcMatch{Pattern: 0, Start: 0, End: 3}) {
		t.Fatalf("LeftmostFirst Find = %+v, want {Pattern:0 Start:0 End:3}", m)
	}

	// ReplaceAll & ReplaceAllString.
	replaced, err := longest.ReplaceAll([]byte("FOO and FOOBAR"), []string{"1", "2"})
	if err != nil {
		t.Fatalf("ReplaceAll: %v", err)
	}
	defer replaced.Close()
	if !bytes.Equal(replaced.Bytes(), []byte("1 and 2")) {
		t.Fatalf("ReplaceAll = %q, want %q", replaced.Bytes(), "1 and 2")
	}

	replacedStr, err := longest.ReplaceAllString("FOOBAR -> FOO", []string{"short", "long"})
	if err != nil || replacedStr != "long -> short" {
		t.Fatalf("ReplaceAllString = (%q, %v), want (\"long -> short\", nil)", replacedStr, err)
	}

	// Mismatched replacement count returns typed RegexErrorRuntime.
	_, err = longest.ReplaceAllString("FOO", []string{"only-one"})
	var runtimeErr RegexErrorRuntime
	if !errors.As(err, &runtimeErr) {
		t.Fatalf("expected RegexErrorRuntime on mismatched replacements, got %T (%v)", err, err)
	}
}
