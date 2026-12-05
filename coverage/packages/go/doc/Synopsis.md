# Independent review of `go/doc.Synopsis`

**Verdict: FAITHFUL**

Evidence SHA-256: `74b5a051fa0ae7b8ca05475ad349a32e8bdb04964eaa9219563b6d5d81e28e7c`

The pinned function delegates through a zero-valued package. The proof establishes that delegation, and native controls show that a symbol known to a populated receiver is retained as bracketed text under the zero package. Sentence cutoff and parser output are checked differentially. The comparison passed 51,017 profiles, including 17 fixed cases. PCG seed pairs were (17,0), (103,0), and (2027,0).

Pinned Go 1.27.0 on Darwin arm64. Models the source-shaped UTF-8 sentence scan, prefix filtering, and final whitespace trim. The kernel proves branch behavior and composition relative to scanner output. Sentence cutoff and byte-level trimming are checked by differential tests. Comment parsing and text rendering are delegated and exercised with independently configured callback fixtures plus literal outputs. Concurrent updates to IllegalPrefixes, panic payload, and storage identity are outside scope.

[Model](../../../../lean/GoLean/Go/Doc/Synopsis.lean) · [Comparison](../../../../difftest/go/doc/synopsis/check.go) · [Reviewer control](../../../../coverage/packages/go/doc/controls/Synopsis/main.go)

```sh
make diff TARGET=go/doc PACKAGE=go/doc SYMBOL=Synopsis
```
