#[allow(clippy::needless_pass_by_value)]
#[scarf::bridge]
pub mod regex {
    use ::regex::bytes;
    use fancy_regex::RegexBuilder as FancyRegexBuilder;
    use scarf::OwnedBytes;

    #[scarf(pod)]
    #[derive(Clone, Copy, Debug, PartialEq, Eq)]
    pub struct MatchSpan {
        pub start: usize,
        pub end: usize,
    }

    #[scarf(pod)]
    #[derive(Clone, Copy, Debug, PartialEq, Eq)]
    pub struct MatchIndex {
        pub index: usize,
    }

    #[scarf(export)]
    #[derive(Clone, Debug, PartialEq, Eq)]
    pub enum RegexError {
        Syntax(String),
        CompiledTooBig(usize),
        Runtime(String),
        BufferTooSmall { need: usize, got: usize },
    }

    #[scarf(record)]
    #[derive(Clone, Copy, Debug, PartialEq, Eq)]
    pub struct CaptureGroup {
        pub start: usize,
        pub end: usize,
        pub matched: bool,
    }

    #[scarf(object)]
    pub struct Regex {
        inner: bytes::Regex,
    }

    #[scarf(object)]
    pub struct RegexSet {
        inner: bytes::RegexSet,
    }

    #[scarf(object)]
    pub struct FancyRegex {
        inner: fancy_regex::Regex,
    }

    fn map_regex_error(err: ::regex::Error) -> RegexError {
        match err {
            ::regex::Error::Syntax(msg) => RegexError::Syntax(msg),
            ::regex::Error::CompiledTooBig(limit) => RegexError::CompiledTooBig(limit),
            other => RegexError::Runtime(other.to_string()),
        }
    }

    fn map_fancy_error(err: fancy_regex::Error) -> RegexError {
        match err {
            fancy_regex::Error::ParseError(..) => RegexError::Syntax(err.to_string()),
            fancy_regex::Error::CompileError(compile_err) => match *compile_err {
                fancy_regex::CompileError::InnerError(ref inner) => {
                    if let Some(limit) = inner.size_limit() {
                        RegexError::CompiledTooBig(limit)
                    } else {
                        RegexError::Syntax(inner.to_string())
                    }
                }
                other => RegexError::Syntax(other.to_string()),
            },
            fancy_regex::Error::RuntimeError(runtime_err) => {
                RegexError::Runtime(runtime_err.to_string())
            }
            other => RegexError::Runtime(other.to_string()),
        }
    }

    impl Regex {
        #[scarf(export)]
        pub fn compile(pattern: &str) -> Result<Self, RegexError> {
            let inner = bytes::Regex::new(pattern).map_err(map_regex_error)?;
            Ok(Self { inner })
        }

        #[scarf(export)]
        pub fn as_str(&self) -> String {
            self.inner.as_str().to_owned()
        }

        #[scarf(export)]
        pub fn is_match(&self, haystack: &[u8]) -> bool {
            self.inner.is_match(haystack)
        }

        #[scarf(export)]
        pub fn find(&self, haystack: &[u8]) -> Option<MatchSpan> {
            self.inner.find(haystack).map(|m| MatchSpan {
                start: m.start(),
                end: m.end(),
            })
        }

        #[scarf(export)]
        pub fn find_at(&self, haystack: &[u8], start: usize) -> Option<MatchSpan> {
            if start > haystack.len() {
                return None;
            }
            self.inner.find_at(haystack, start).map(|m| MatchSpan {
                start: m.start(),
                end: m.end(),
            })
        }

        #[scarf(export)]
        pub fn find_all(&self, haystack: &[u8]) -> Vec<MatchSpan> {
            self.inner
                .find_iter(haystack)
                .map(|m| MatchSpan {
                    start: m.start(),
                    end: m.end(),
                })
                .collect()
        }

        #[scarf(export)]
        pub fn find_all_into(
            &self,
            haystack: &[u8],
            out: &mut [MatchSpan],
        ) -> Result<usize, RegexError> {
            let mut count = 0;
            for m in self.inner.find_iter(haystack) {
                if count < out.len() {
                    out[count] = MatchSpan {
                        start: m.start(),
                        end: m.end(),
                    };
                }
                count += 1;
            }
            if count > out.len() {
                return Err(RegexError::BufferTooSmall {
                    need: count,
                    got: out.len(),
                });
            }
            Ok(count)
        }

        #[scarf(export)]
        pub fn captures(&self, haystack: &[u8]) -> Option<Vec<CaptureGroup>> {
            self.inner.captures(haystack).map(|caps| {
                caps.iter()
                    .map(|group| match group {
                        Some(m) => CaptureGroup {
                            start: m.start(),
                            end: m.end(),
                            matched: true,
                        },
                        None => CaptureGroup {
                            start: 0,
                            end: 0,
                            matched: false,
                        },
                    })
                    .collect()
            })
        }

        #[scarf(export)]
        pub fn replace_all(&self, haystack: &[u8], replacement: &[u8]) -> OwnedBytes {
            OwnedBytes::new(self.inner.replace_all(haystack, replacement).into_owned())
        }

        #[scarf(export)]
        pub fn count_matches(&self, haystack: &[u8]) -> usize {
            self.inner.find_iter(haystack).count()
        }
    }

    impl RegexSet {
        #[scarf(export)]
        pub fn compile(patterns: Vec<String>) -> Result<Self, RegexError> {
            let inner = bytes::RegexSet::new(patterns).map_err(map_regex_error)?;
            Ok(Self { inner })
        }

        #[scarf(export)]
        pub fn len(&self) -> usize {
            self.inner.len()
        }

        #[scarf(export)]
        pub fn is_empty(&self) -> bool {
            self.inner.is_empty()
        }

        #[scarf(export)]
        pub fn is_match(&self, haystack: &[u8]) -> bool {
            self.inner.is_match(haystack)
        }

        #[scarf(export)]
        pub fn matches(&self, haystack: &[u8]) -> Vec<usize> {
            self.inner.matches(haystack).into_iter().collect()
        }

        #[scarf(export)]
        pub fn matches_into(
            &self,
            haystack: &[u8],
            out: &mut [MatchIndex],
        ) -> Result<usize, RegexError> {
            let mut count = 0;
            for index in self.inner.matches(haystack) {
                if count < out.len() {
                    out[count] = MatchIndex { index };
                }
                count += 1;
            }
            if count > out.len() {
                return Err(RegexError::BufferTooSmall {
                    need: count,
                    got: out.len(),
                });
            }
            Ok(count)
        }
    }

    impl FancyRegex {
        #[scarf(export)]
        pub fn compile(pattern: &str) -> Result<Self, RegexError> {
            let inner = fancy_regex::Regex::new(pattern).map_err(map_fancy_error)?;
            Ok(Self { inner })
        }

        #[scarf(export)]
        pub fn compile_with_limit(
            pattern: &str,
            backtrack_limit: usize,
        ) -> Result<Self, RegexError> {
            let inner = FancyRegexBuilder::new(pattern)
                .backtrack_limit(backtrack_limit)
                .build()
                .map_err(map_fancy_error)?;
            Ok(Self { inner })
        }

        #[scarf(export)]
        pub fn as_str(&self) -> String {
            self.inner.as_str().to_owned()
        }

        #[scarf(export)]
        pub fn is_match(&self, text: &str) -> Result<bool, RegexError> {
            self.inner.is_match(text).map_err(map_fancy_error)
        }

        #[scarf(export)]
        pub fn find(&self, text: &str) -> Result<Option<MatchSpan>, RegexError> {
            let found = self.inner.find(text).map_err(map_fancy_error)?;
            Ok(found.map(|m| MatchSpan {
                start: m.start(),
                end: m.end(),
            }))
        }

        #[scarf(export)]
        pub fn find_all(&self, text: &str) -> Result<Vec<MatchSpan>, RegexError> {
            self.inner
                .find_iter(text)
                .map(|res| {
                    res.map(|m| MatchSpan {
                        start: m.start(),
                        end: m.end(),
                    })
                    .map_err(map_fancy_error)
                })
                .collect()
        }

        #[scarf(export)]
        pub fn find_all_into(
            &self,
            text: &str,
            out: &mut [MatchSpan],
        ) -> Result<usize, RegexError> {
            let mut count = 0;
            for res in self.inner.find_iter(text) {
                let m = res.map_err(map_fancy_error)?;
                if count < out.len() {
                    out[count] = MatchSpan {
                        start: m.start(),
                        end: m.end(),
                    };
                }
                count += 1;
            }
            if count > out.len() {
                return Err(RegexError::BufferTooSmall {
                    need: count,
                    got: out.len(),
                });
            }
            Ok(count)
        }

        #[scarf(export)]
        pub fn captures(&self, text: &str) -> Result<Option<Vec<CaptureGroup>>, RegexError> {
            let caps = self.inner.captures(text).map_err(map_fancy_error)?;
            Ok(caps.map(|caps| {
                caps.iter()
                    .map(|group| match group {
                        Some(m) => CaptureGroup {
                            start: m.start(),
                            end: m.end(),
                            matched: true,
                        },
                        None => CaptureGroup {
                            start: 0,
                            end: 0,
                            matched: false,
                        },
                    })
                    .collect()
            }))
        }

        #[scarf(export)]
        pub fn replace_all(&self, text: &str, replacement: &str) -> Result<String, RegexError> {
            let replaced = self
                .inner
                .try_replacen(text, 0, replacement)
                .map_err(map_fancy_error)?;
            Ok(replaced.into_owned())
        }
    }
}

#[cfg(test)]
mod tests {
    use super::regex::{
        CaptureGroup, FancyRegex, MatchIndex, MatchSpan, Regex, RegexError, RegexSet,
    };

    #[test]
    fn regex_matching_and_zero_copy_spans() {
        let re = Regex::compile(r"\d+").unwrap();
        assert_eq!(re.as_str(), r"\d+");
        assert!(re.is_match(b"order 42 ready"));
        assert!(!re.is_match(b"no digits"));

        let haystack = b"a12 b345 c6";
        assert_eq!(re.find(haystack), Some(MatchSpan { start: 1, end: 3 }));
        assert_eq!(
            re.find_at(haystack, 3),
            Some(MatchSpan { start: 5, end: 8 })
        );
        assert_eq!(re.find_at(haystack, 999), None);
        assert_eq!(re.count_matches(haystack), 3);

        let all = re.find_all(haystack);
        assert_eq!(
            all,
            vec![
                MatchSpan { start: 1, end: 3 },
                MatchSpan { start: 5, end: 8 },
                MatchSpan { start: 10, end: 11 },
            ]
        );

        let mut buf = [MatchSpan { start: 0, end: 0 }; 2];
        assert_eq!(
            re.find_all_into(haystack, &mut buf),
            Err(RegexError::BufferTooSmall { need: 3, got: 2 })
        );

        let mut exact = [MatchSpan { start: 0, end: 0 }; 3];
        assert_eq!(re.find_all_into(haystack, &mut exact), Ok(3));
        assert_eq!(exact.as_slice(), all.as_slice());

        // Raw non-UTF-8 bytes work without UTF-8 validation.
        let raw = b"\xff\xfe99\xff";
        assert_eq!(re.find(raw), Some(MatchSpan { start: 2, end: 4 }));
    }

    #[test]
    fn regex_captures_replace_and_errors() {
        let re = Regex::compile(r"(\w+)(?::(\d+))?").unwrap();
        let caps = re.captures(b"host").unwrap();
        assert_eq!(
            caps,
            vec![
                CaptureGroup {
                    start: 0,
                    end: 4,
                    matched: true,
                },
                CaptureGroup {
                    start: 0,
                    end: 4,
                    matched: true,
                },
                CaptureGroup {
                    start: 0,
                    end: 0,
                    matched: false,
                },
            ]
        );

        let replaced = re.replace_all(b"foo:80 bar:443", b"$1=$2");
        assert_eq!(&*replaced, b"foo=80 bar=443");

        assert!(matches!(Regex::compile("("), Err(RegexError::Syntax(_))));
        assert!(matches!(
            Regex::compile("a{10000000}"),
            Err(RegexError::CompiledTooBig(_))
        ));
    }

    #[test]
    fn regex_set_multi_pattern() {
        let empty = RegexSet::compile(vec![]).unwrap();
        assert!(empty.is_empty());
        assert_eq!(empty.len(), 0);

        let set = RegexSet::compile(vec![
            r"\bERROR\b".to_owned(),
            r"\bWARN\b".to_owned(),
            r"timeout=\d+".to_owned(),
        ])
        .unwrap();
        assert!(!set.is_empty());
        assert_eq!(set.len(), 3);
        assert!(set.is_match(b"ERROR timeout=500"));
        assert_eq!(set.matches(b"ERROR timeout=500"), vec![0, 2]);

        let mut small = [MatchIndex { index: 0 }; 1];
        assert_eq!(
            set.matches_into(b"ERROR timeout=500", &mut small),
            Err(RegexError::BufferTooSmall { need: 2, got: 1 })
        );

        let mut ok_buf = [MatchIndex { index: 0 }; 3];
        assert_eq!(set.matches_into(b"ERROR timeout=500", &mut ok_buf), Ok(2));
        assert_eq!(
            &ok_buf[..2],
            &[MatchIndex { index: 0 }, MatchIndex { index: 2 }]
        );
    }

    #[test]
    fn fancy_regex_lookaround_backref_and_limits() {
        let dup = FancyRegex::compile(r"\b(\w+)\s+\1\b").unwrap();
        assert_eq!(dup.as_str(), r"\b(\w+)\s+\1\b");
        assert_eq!(dup.is_match("the the quick fox fox"), Ok(true));
        assert_eq!(dup.is_match("the quick brown fox"), Ok(false));

        let spans = dup.find_all("the the quick fox fox").unwrap();
        assert_eq!(
            spans,
            vec![
                MatchSpan { start: 0, end: 7 },
                MatchSpan { start: 14, end: 21 },
            ]
        );
        assert_eq!(
            dup.replace_all("the the quick fox fox", "$1").unwrap(),
            "the quick fox"
        );

        let lookaround = FancyRegex::compile(r"(?<=\$)\d+(?=\.\d{2})").unwrap();
        assert_eq!(
            lookaround.find("price: $42.99"),
            Ok(Some(MatchSpan { start: 8, end: 10 }))
        );

        let mut small = [MatchSpan { start: 0, end: 0 }; 1];
        assert_eq!(
            dup.find_all_into("the the quick fox fox", &mut small),
            Err(RegexError::BufferTooSmall { need: 2, got: 1 })
        );

        let caps = dup.captures("say hi hi!").unwrap().unwrap();
        assert_eq!(
            caps,
            vec![
                CaptureGroup {
                    start: 4,
                    end: 9,
                    matched: true,
                },
                CaptureGroup {
                    start: 4,
                    end: 6,
                    matched: true,
                },
            ]
        );

        // Backtrack limit enforcement (lookahead inside repetition forces
        // backtracking VM).
        let evil = FancyRegex::compile_with_limit(r"(a+(?=a))+b", 50).unwrap();
        let err = evil.is_match("aaaaaaaaaaaaaaaaaaaaaaaaac").unwrap_err();
        assert!(matches!(err, RegexError::Runtime(_)));

        // Syntax error maps to RegexError::Syntax.
        assert!(matches!(
            FancyRegex::compile("(unclosed"),
            Err(RegexError::Syntax(_))
        ));
    }
}
