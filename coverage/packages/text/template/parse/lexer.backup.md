# Independent review of `text/template/parse.lexer.backup`

**Verdict: FAITHFUL**

Evidence SHA-256: `1914c4679687c45b08047c8f5ae44b5a6f3b7ca0a7791e3c9eb04c2ccf1a7e21`

Pinned Go backs up by the previous UTF-8 rune width, adjusts line count for LF, and leaves sticky EOF unchanged. Peek calls next and then backup, so an interior cursor can move even while returning RuneError. The Lean proofs characterize those branches and delegate UTF-8 decoding to the existing models. Tokenization and panic details are outside scope.

The comparison passed 51,168 profiles per declaration on Go 1.27.0, Darwin arm64, including 168 fixed profiles and 17,000 per PCG seed pair (17,0), (103,0), and (2027,0). The native reviewer control rejects backing up a single byte and peeking by reading a copy of the lexer.

[Model](../../../../../lean/GoLean/Text/Template/Parse/LexerBackupPeek.lean) · [Comparison](../../../../../difftest/text/template/parse/lexer-backup-peek/check.go) · [Control](../../../../../difftest/text/template/parse/lexer-backup-peek/review/main.go)
