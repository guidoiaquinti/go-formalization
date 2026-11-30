# Independent review of `cmd/compile/internal/syntax.PosBase.Trimmed`

**Verdict: FAITHFUL**

Evidence SHA-256: `f06a69adab7ecf8f4201cfb7b59094c5f89c5dcfdb26ac6685e6100e39f0766c`

## Independent review, 2026-11-28

The getter returns the stored trim flag, with false for nil. Always returning false fails the two true fixtures.

The pinned same-package Go overlay, independent position oracle and Lean matched 1,800 fixed and 60,000 sampled rows under Go 1.27.0 on darwin/arm64. Seeds were 17, 2718 and 65537. The four reviewer fixtures passed.

The preceding digest was `dca9b41a427bcccae0527cd0e783278cc8ccc9bcb08a6eec494bcf947bc8653e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d5e0bc8dfb52ed6a10ce50592c086e8b27f1306e09d4422920891b291dc95bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa4ae59e8b5fba81de69a60ef577e0f85a3a531b074603a6cb051f308acbfb90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `447acc70c184c11a56c570173fb32130621057ed8516118611e066e581988b2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `633d63e24be7267977f272db56c65719afad20aace9c0714c66a69c9a06dd7ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89b777cbb79b23db41e8bb30161d583d36e2108299e7a42c7b3d8b92b076f1be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b846e6469ccef29926c92add52ff5332f915ef0a73ffed11b9252c6e7771fe3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `896d40654371b0f31aee45f40831c3856d048488f6e51fa68ae1a19879bd0fdb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1447f1bb7ecb6c6e665ad82c2d992da12a55ae4721f4925883dd36f4232ce946`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f2bdd8e1e29e629f0d4b0e128d81959ef52ae3655fcfd4f75577f1d1e64f883`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `513866cfa76a2660b4dfc53bed412b9ba583a866466208da8d3cec5428751e9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d43ce12f08474435a2fd925ed5d880249e07a353656abba483608d1a020b680e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32bd413d2744f31223daa2499bf271c6613860528565316112205d33471c77ef`.

Returns the stored trim flag or false for nil. I checked native position saturation, self-referential file bases, nil defaults, and immediate directive anchors. Display uses relative coordinates and adds the absolute bracket when the rendered fields differ. Comparison uses relative filename and the stored physical line and column, so bases with distinct identities can compare equal.

Pinned Go 1.27.0 and compiled Lean agree on 1,800 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Four independent literal fixtures exercise the saturation edge, nil and self-rooted bases, nested directive identities, physical column ordering, and the UTF-8 rendering witness. The reviewer checks reject a changed result for each declaration. The claim covers the declared ordinary in-memory position profiles and coordinates at or after their anchors. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/syntax/position-display/review
```

Evidence SHA-256: `Evidence SHA-256: `c750062a6fccecd8590ee0bd88b85796f5cf6690aa636d4736d47974ddb2307d``

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
