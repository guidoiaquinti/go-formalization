# Independent review of `go/doc/comment.textPrinter.text`

**Verdict: FAITHFUL**

Evidence SHA-256: `74548734f7418cb7e53622f40879101720970686b4e9f2c64f8125c5d0bb077c`

Independent revalidation checked the pinned source and the registered theorem scope. The differential passed 60,012 profiles and the registered reviewer control on Go 1.27.0 darwin/arm64, with PCG seeds 17, 2718 and 65537 on stream 0.

Flattens inline text into the scratch buffer, splits it into fields and resets scratch before writing. Appends a single line when wrapping is disabled or there are no fields, otherwise uses wrap with the rune width of the indent subtracted. Only continuation lines receive the prefix and indent, and each line ends with the pinned trimmed newline.

Six native controls checked scratch reset, unread output contents, wrapping and continuation prefix. Native source mutants counting indent bytes, prefixing the first line or omitting scratch reset failed.

Same-package Go 1.27.0 darwin/arm64 and compiled Lean compared against independent field joining and rendering. Twelve fixed cases and 60,000 PCG profiles at seeds 17, 2718 and 65537, stream 0. Covers nested text nodes, initially nonempty scratch/output, consumed output prefixes, Unicode whitespace and indentation, malformed and split UTF-8 bytes, no fields, and nil printer or buffer.

Reuses the pinned oneLongLine, strings.Fields, wrap and writeNL models. The theorem characterizes folding rendered lines and the exact wrapping-disabled result. Models finite acyclic text with nonnil links, ignored nil text interfaces, and buffer unread bytes; excludes allocation details, typed nil links, panic payloads, and native integer overflow. Native expected break positions delegate to pinned wrap.

[Model](../../../../../lean/GoLean/Go/Doc/Comment/TextPrinterText.lean) · [Comparison](../../../../../difftest/go/doc/comment/text-printer-text/check.go) · [Reviewer control](../../../../../difftest/go/doc/comment/text-printer-text/review/main.go)

```sh
make diff TARGET=go/doc/comment PACKAGE=go/doc/comment SYMBOL=textPrinter.text
```
