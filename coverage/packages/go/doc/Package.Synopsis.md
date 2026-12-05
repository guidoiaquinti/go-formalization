# Independent review of `go/doc.Package.Synopsis`

**Verdict: FAITHFUL**

Evidence SHA-256: `09de87f7664de3d22e50654975752c424e04939a4da99b00788f0130227b0497`

The pinned method selects the sentence, rejects live illegal prefixes, configures the bound parser and unlimited-width text printer, and retains only a first paragraph. Lean proves the branches and delegation relative to sentence selection. Native controls distinguish paragraph, code and indentation boundaries and mutate the live IllegalPrefixes list. Lean rejected bypassing the illegal-prefix gate. The comparison passed 51,017 profiles, including 17 fixed cases. PCG seed pairs were (17,0), (103,0), and (2027,0).

Pinned Go 1.27.0 on Darwin arm64. Models the source-shaped UTF-8 sentence scan, prefix filtering, and final whitespace trim. The kernel proves branch behavior and composition relative to scanner output. Sentence cutoff and byte-level trimming are checked by differential tests. Comment parsing and text rendering are delegated and exercised with independently configured callback fixtures plus literal outputs. Concurrent updates to IllegalPrefixes, panic payload, and storage identity are outside scope.

[Model](../../../../lean/GoLean/Go/Doc/Synopsis.lean) · [Comparison](../../../../difftest/go/doc/synopsis/check.go) · [Reviewer control](../../../../coverage/packages/go/doc/controls/Synopsis/main.go)

```sh
make diff TARGET=go/doc PACKAGE=go/doc SYMBOL=Package.Synopsis
```
