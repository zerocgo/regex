### regex

[![CI](https://github.com/zerocgo/regex/actions/workflows/ci.yml/badge.svg)](https://github.com/zerocgo/regex/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/zerocgo/regex.svg)](https://pkg.go.dev/github.com/zerocgo/regex)

Zero-`cgo` Go bindings for Rust's linear-time SIMD [`regex`](https://github.com/rust-lang/regex), multi-literal [`aho-corasick`](https://github.com/BurntSushi/aho-corasick), and lookaround/backreference [`fancy-regex`](https://github.com/fancy-regex/fancy-regex) powered by [`scarf`](https://github.com/ekesti/scarf).

Provides linear-time SIMD regex (`Regex`, `RegexSet`) with builder options, named capture groups, and zero-allocation split spans, SIMD multi-literal scanning and replacement (`AhoCorasick`), and lookahead/lookbehind/backreferences with configurable backtrack limits (`FancyRegex`) with `CGO_ENABLED=0` across 64-bit `linux`, `darwin`, and `windows` (`amd64` and `arm64`).

#### Usage

```sh
go get github.com/zerocgo/regex
```

```go
// Linear-time SIMD regex with builder options, named captures, and split:
opts := regex.DefaultRegexOptions()
opts.CaseInsensitive = true
opts.MultiLine = true
re, err := regex.RegexCompileWithOptions(`^(?P<key>[a-z]+)=(?P<val>.+)$`, opts)
if err != nil {
	log.Fatal(err)
}
defer re.Close()

fields := re.NamedCapturesMap("HOST=example.com") // map[key:HOST val:example.com]

// Zero-copy batch match offsets into caller-owned slice:
spans := make([]regex.MatchSpan, 16)
n, err := re.FindAllInto(haystack, spans)

// Zero-allocation split spans or Go string split:
sep, _ := regex.RegexCompile(`,\s*`)
defer sep.Close()
parts := sep.SplitString("a, b, c") // []string{"a", "b", "c"}

// SIMD Aho-Corasick multi-literal search and replacement:
acOpts := regex.DefaultAhoCorasickOptions()
acOpts.AsciiCaseInsensitive = true
acOpts.MatchKind = regex.MatchKindLeftmostLongest
ac, err := regex.AhoCorasickCompileWithOptions([]string{"foo", "foobar"}, acOpts)
if err != nil {
	log.Fatal(err)
}
defer ac.Close()

matches := make([]regex.AcMatch, 32)
count, err := ac.FindAllInto(haystack, matches)
replaced, err := ac.ReplaceAllString("FOOBAR and FOO", []string{"1", "2"}) // "2 and 1"

// Multi-pattern regex set matching in a single pass:
set, err := regex.RegexSetCompile([]string{`\bERROR\b`, `\bWARN\b`, `timeout=\d+`})
if err != nil {
	log.Fatal(err)
}
defer set.Close()
indices := set.Matches(line)

// Lookaround and backreferences with bounded backtracking:
fancy, err := regex.FancyRegexCompileWithLimit(`\b(?P<word>\w+)\s+(?P=word)\b`, 10_000)
if err != nil {
	log.Fatal(err)
}
defer fancy.Close()
deduped, err := fancy.ReplaceAll("the the fox fox", "$1")
```

#### Benchmarks

Measured on Linux `amd64` (Ryzen 7 PRO 8840HS, Go 1.27.3 `CGO_ENABLED=0`, 64 KB log haystack, release `cdylib` with `lto = "fat"`, reproducible via `just bench`):

| Workload | `zerocgo/regex` | Go stdlib (`regexp`) | Speedup vs stdlib |
| --- | ---: | ---: | ---: |
| Email `FindAllInto` (64 KB) | `42.7 µs` (`1.53 GB/s`, `0 B`) | `1.85 ms` (`35.4 MB/s`, `41 KB`) | **43.3x** |
| Email `ReplaceAll` (64 KB) | `47.1 µs` (`1.39 GB/s`, `96 B`) | `1.86 ms` (`35.3 MB/s`, `286 KB`) | **39.4x** |
| 8-pattern `AhoCorasick.FindAllInto` (64 KB) | `107 µs` (`615 MB/s`, `0 B`) | - | - |
| Backreference `FancyRegex.FindAllInto` (`\b(\w+)\s+\1\b`) | `3.34 µs` (`0 B`) | not supported | - |
| Literal-prefix `IsMatch` miss (64 KB) | `1.04 µs` (`62.8 GB/s`, `0 B`) | `728 ns` (`90.0 GB/s`, `0 B`) | `0.7x` |

### License

[MIT](LICENSE). Made by [Ray](https://github.com/so1ve) & [Ekesti Labs](https://github.com/ekesti) with ♥️
