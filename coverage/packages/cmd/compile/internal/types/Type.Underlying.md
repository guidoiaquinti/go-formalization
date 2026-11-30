# Independent review of `cmd/compile/internal/types.Type.Underlying`

**Verdict: FAITHFUL**

The accessor preserves nil, self and distinct underlying pointers. Always returning self changes three fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed all 108 combinations of the fixture domains and five independent literal cases. All registered properties passed the scoped Lean kernel audit. The restored executable passed after the injected faults. Native resolves exact interface, pointer and position identities, and Lean uses opaque tokens.

Scope is a nonnil Type receiver with absent or deterministic nonnil object metadata. Typed nil, panicking callbacks and type resolution are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/types/object-links/review
```
Evidence SHA-256: `a63db3b6b76c3f835e5404e2111a449e3030eaf432d85f7a0bfd973249047e4c`

Substituting the object identity for the underlying type fails the fixed control. The five fixed Go and Lean fixtures rejected four altered outcomes. All 108 finite link combinations also passed. The native replay used Go 1.27.0 on darwin/arm64.

Previous fingerprint `d7f6630bfb8e2746de576aff7ef52ddefe46c6f5d8d85aff1d5b3679b259897e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a0f8935222c21386e2636075d95a075d9623bfbe83f8dfd6765bfba84f675c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dff840a625bd8bbd68303588254c1564eb35939bf2e39a7b70a7fdae6701803c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57a0a8f77e10768eeef9edf8dfa606672e4a203828bde8a25faebf2c1c461d72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb92bb7c5f5928ac12166795e6b385295658c62cbf04b44a4b93bba268a5e258`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a9d2de823ad3a5335c49883dbbc0c902c33bb05d0e91ebd7f97450602337893`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9c2354df4e8580ce51f20ec053d640b7137d067d9be63c75d22d6095b93d40d`.
