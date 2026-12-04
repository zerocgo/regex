### regex

[![CI](https://github.com/zerocgo/regex/actions/workflows/ci.yml/badge.svg)](https://github.com/zerocgo/regex/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/zerocgo/regex.svg)](https://pkg.go.dev/github.com/zerocgo/regex)

Zero-`cgo` Go bindings for Rust's linear-time SIMD [`regex`](https://github.com/rust-lang/regex) and lookaround/backreference [`fancy-regex`](https://github.com/fancy-regex/fancy-regex) powered by [`scarf`](https://github.com/ekesti/scarf).

Provides linear-time SIMD matching (`Regex`, `RegexSet`) alongside lookahead, lookbehind, and backreferences with configurable backtrack limits (`FancyRegex`) with `CGO_ENABLED=0` across 64-bit `linux`, `darwin`, and `windows` (`amd64` and `arm64`).

#### Usage

```sh
go get github.com/zerocgo/regex
```

```go
// Linear-time SIMD regex on bytes or strings:
re, err := regex.RegexCompile(`\d+`)
if err != nil {
	log.Fatal(err)
}
defer re.Close()

// Zero-copy batch match offsets into caller-owned slice:
spans := make([]regex.MatchSpan, 16)
n, err := re.FindAllInto(haystack, spans)

// Multi-pattern set matching in a single pass:
set, err := regex.RegexSetCompile([]string{`\bERROR\b`, `\bWARN\b`, `timeout=\d+`})
if err != nil {
	log.Fatal(err)
}
defer set.Close()
indices := set.Matches(line)

// Lookaround and backreferences with bounded backtracking:
fancy, err := regex.FancyRegexCompileWithLimit(`\b(\w+)\s+\1\b`, 10_000)
if err != nil {
	log.Fatal(err)
}
defer fancy.Close()
deduped, err := fancy.ReplaceAll("the the fox fox", "$1")
```

### License

[MIT](LICENSE). Made by [Ray](https://github.com/so1ve) & [Ekesti Labs](https://github.com/ekesti) with ♥️
