package regex

import (
	"runtime"
	"unsafe"
)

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
