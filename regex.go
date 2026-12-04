package regex

import (
	"runtime"
	"unsafe"
)

// DefaultRegexOptions returns default compilation options matching RegexCompile
// (Unicode enabled, default compiled size limit).
func DefaultRegexOptions() RegexOptions {
	return RegexOptions{
		Unicode: true,
	}
}

// DefaultAhoCorasickOptions returns default compilation options matching
// AhoCorasickCompile (case-sensitive, standard match semantics).
func DefaultAhoCorasickOptions() AhoCorasickOptions {
	return AhoCorasickOptions{
		MatchKind: MatchKindStandard,
	}
}

// stringBytes returns a read-only byte slice view of s without copying.
// Callers must pass the result only to non-mutating functions that do not
// retain the slice, and keep s alive across the call.
func stringBytes(s string) []byte {
	return unsafe.Slice(unsafe.StringData(s), len(s))
}

// IsMatchString reports whether the regex matches anywhere in s.
func (o *Regex) IsMatchString(s string) bool {
	matched := o.IsMatch(stringBytes(s))
	runtime.KeepAlive(s)
	return matched
}

// FindString returns the leftmost match in s, or ("", false) if none exists.
func (o *Regex) FindString(s string) (string, bool) {
	span := o.Find(stringBytes(s))
	runtime.KeepAlive(s)
	if span == nil {
		return "", false
	}
	return s[span.Start:span.End], true
}

// FindAllString returns all successive non-overlapping matches in s.
func (o *Regex) FindAllString(s string) []string {
	spans := o.FindAll(stringBytes(s))
	runtime.KeepAlive(s)
	if len(spans) == 0 {
		return nil
	}
	out := make([]string, len(spans))
	for i, span := range spans {
		out[i] = s[span.Start:span.End]
	}
	return out
}

// ReplaceAllString replaces all non-overlapping matches in s with replacement,
// supporting $1 / ${name} capture expansion.
func (o *Regex) ReplaceAllString(s, replacement string) string {
	out := o.ReplaceAll(stringBytes(s), stringBytes(replacement))
	runtime.KeepAlive(s)
	runtime.KeepAlive(replacement)
	defer out.Close()
	return string(out.Bytes())
}

// CountMatchesString returns the number of non-overlapping matches in s.
func (o *Regex) CountMatchesString(s string) uint {
	n := o.CountMatches(stringBytes(s))
	runtime.KeepAlive(s)
	return n
}

// SplitString splits s by matches of the regex and returns the substrings
// between matches.
func (o *Regex) SplitString(s string) []string {
	spans := o.SplitSpans(stringBytes(s))
	runtime.KeepAlive(s)
	out := make([]string, len(spans))
	for i, span := range spans {
		out[i] = s[span.Start:span.End]
	}
	return out
}

// NamedCapturesMap returns a map from matched capture group names to their
// matched substrings in s, or nil if the regex does not match s.
func (o *Regex) NamedCapturesMap(s string) map[string]string {
	caps := o.NamedCaptures(stringBytes(s))
	runtime.KeepAlive(s)
	if caps == nil {
		return nil
	}
	out := make(map[string]string, len(*caps))
	for _, c := range *caps {
		out[c.Name] = s[c.Start:c.End]
	}
	return out
}

// IsMatchString reports whether any pattern in the set matches s.
func (o *RegexSet) IsMatchString(s string) bool {
	matched := o.IsMatch(stringBytes(s))
	runtime.KeepAlive(s)
	return matched
}

// MatchesString returns the sorted indices of all patterns in the set that match s.
func (o *RegexSet) MatchesString(s string) []uint {
	matches := o.Matches(stringBytes(s))
	runtime.KeepAlive(s)
	return matches
}

// FindString returns the leftmost match in s, or ("", false, nil) if none exists.
func (o *FancyRegex) FindString(s string) (string, bool, error) {
	span, err := o.Find(s)
	if err != nil || span == nil {
		return "", false, err
	}
	return s[span.Start:span.End], true, nil
}

// FindAllString returns all successive non-overlapping matches in s.
func (o *FancyRegex) FindAllString(s string) ([]string, error) {
	spans, err := o.FindAll(s)
	if err != nil {
		return nil, err
	}
	if len(spans) == 0 {
		return nil, nil
	}
	out := make([]string, len(spans))
	for i, span := range spans {
		out[i] = s[span.Start:span.End]
	}
	return out, nil
}

// NamedCapturesMap returns a map from matched capture group names to their
// matched substrings in s, or (nil, nil) if the regex does not match s.
func (o *FancyRegex) NamedCapturesMap(s string) (map[string]string, error) {
	caps, err := o.NamedCaptures(s)
	if err != nil || caps == nil {
		return nil, err
	}
	out := make(map[string]string, len(*caps))
	for _, c := range *caps {
		out[c.Name] = s[c.Start:c.End]
	}
	return out, nil
}

// IsMatchString reports whether any literal pattern matches anywhere in s.
func (o *AhoCorasick) IsMatchString(s string) bool {
	matched := o.IsMatch(stringBytes(s))
	runtime.KeepAlive(s)
	return matched
}

// ReplaceAllString replaces all non-overlapping literal matches in s with the
// corresponding entry in replacements.
func (o *AhoCorasick) ReplaceAllString(s string, replacements []string) (string, error) {
	out, err := o.ReplaceAll(stringBytes(s), replacements)
	runtime.KeepAlive(s)
	if err != nil {
		return "", err
	}
	defer out.Close()
	return string(out.Bytes()), nil
}
