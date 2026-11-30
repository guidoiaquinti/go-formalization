# Independent review of `math/big.ErrNaN.Error`

**Verdict: FAITHFUL**

Evidence SHA-256: `875ed973e61df355eb20a2d640b6915ede4318fa64af9c33d6b34ba81e88cb34`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b1d2ef92e08c86567e5fa1822c0464d1437a9f4cedf227ae5ede2eb484acd102`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `39702f002c43918759c57e8654395d538a809879c0e87c690985c2e3d7a05d85`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `92294e495bf451e985edad87f9fef1c6cfc4daa316c7cf8113674e39f5e1135c`.

I independently replayed 1,980 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The independent control passed its fixed fixtures. The scoped model, Go check and control match the reviewed files. Previous digest `4ee9d48e4ea5a4a34ad006d75084836d2c158839aa92f0fc2138fe0805bc0738`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `adf3771ceb584fa8d722f8de200bb5a0f9d0948d20ace3374ac45999b4e0d5b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34e5f486a27436204ac6e5b3752491d37cec1a16737c45ee2f47c379c8fb5e66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c6e8ea62ed7aacfc2356c354ac2901b9c4c59baf0516490f97fef84d8d21a2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38a4039763092c098a3c59be71904cf17072663179a2aedcf165bcc5eb554531`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3285d8dde391a175d384e97e4b7fd6a39e4a8c7a0fa0219b83f403a083ca661f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `137d57224b7b05cc6897fcc0e9e77b9ec7ad92d8f0a63a8088956546fa2e9e17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d293f0ec7d534350998aada3e5561b1aa415f7c6124b70ecd9ff37315769bfd9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `959503f8d9419bd4df0b2843557cfdaa1439a730a0874cb659555111abe2e1bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a78129baeafebcb70fc9022ff771ba350f53f7f9dd35e530998c07e0142b45aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e59290cb8ff6deef502f22ac25590050c8e0767c6c45759adf7bb36027c668cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `172f7a598e997c70bb099bc0a647b34d04cb7c042b0ee8a3decc37caf08cbbc7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0af91409eddcceb53328e1bb02980a720eac1165b78c738649f41e5fdf89426e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac10d5f2617cf8eae270c13314190f3426a148c94a6bf52bfc9ae1d2f38c03aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3817b4c2f54d745142299b9e7e6b5de0c491a0ec0e32998e3d2c79ea5d3ce655`.

Returns the stored error text byte-for-byte. I checked the precision defaults and clamp, unsigned versus signed integer interpretation, and signed binary64 cases. SetFloat64 initializes default precision before raising ErrNaN, preserving the previous form, sign, mode, and accuracy. NewFloat reports its own NaN message. The error method returns the raw message.

Pinned Go 1.27.0 and compiled Lean agree on 1,980 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Three independent literal fixtures exercise the precision ceiling, signed zero, the smallest negative binary64 subnormal, minimum int64, the initial precision of a 65-bit integer, and NaN error and receiver state. The reviewer checks reject a changed result for each declaration. The claim covers valid states and bounded input magnitudes. The native host width determines whether the precision request can exceed the clamp ceiling. Backing allocation and malformed receivers are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/math/big/float-construct/review
```

Evidence SHA-256: `Evidence SHA-256: `fed46de2ef4bc944736973f47a9383188e9c3a82540e95c31ec122d5e0adb3ea``
