# Independent review of `runtime.funcNamePiecesForPrint`

**Verdict: FAITHFUL**

Evidence SHA-256: `4544784f8ce942f0041ec2718429f43ed736b083e06670d03738a15a42823de7`

The pinned source returns an unchanged name in the first position for a plain name. For one balanced outer group, it returns the head, ellipsis and tail in the first three positions and leaves the rest empty. With two groups it returns head, ellipsis, intervening text, ellipsis and tail. The three Lean theorems establish those exact field assignments. The balanced-body proof handles nesting in either group and returns the suffix after its matching closing bracket. Malformed input, invalid UTF-8 and more than two outer groups are outside scope.

The exact comparison passed 60,180 profiles on Go 1.27.0 darwin/arm64. The runtime package's existing test bridge calls the exact declaration and compares all five fields. The domain contains 180 fixed profiles and 60,000 cases across PCG seeds `(17,0)`, `(103,0)`, and `(2027,0)`.

The independent runnable control adds six exact tuples, including adjacent outer groups with an empty middle and nested groups with multibyte surrounding text. For `名[]-fm`, it requires `-fm` in the third field. Temporarily moving the model's one-group suffix to the fifth field preserves the assembled string but fails the registered one-group theorem. The control checks the split independently of assembly.

Run `make diff TARGET=runtime PACKAGE=runtime SYMBOL=funcNamePiecesForPrint` and `go run difftest/runtime/function-name-pieces/review/main.go`.
