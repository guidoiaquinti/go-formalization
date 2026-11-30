# Independent review of `time.loadTzinfoFromDirOrZip`

**Verdict: FAITHFUL**

Evidence SHA-256: `2c8ea52dd557dda1bc789680d2d8891a66af7e5c6eb11805190de7d8f4c4369f`

The ZIP guard requires strictly more than four bytes and the exact lowercase suffix. Literal cases distinguish a bare .zip directory, an uppercase extension, and genuine ZIP dispatch. The empty source uses the name alone and directory-only dispatch bypasses the tzdata callback.

The Go 1.27.0 darwin/arm64 and Lean replay passed 60,288 shared dispatch cases at seeds 17, 2718 and 65537. Nine fixed Go and Lean controls rejected eight altered routes. Filesystem and ZIP outcomes are checked with isolated fixtures. The model covers dispatch and backend arguments.
