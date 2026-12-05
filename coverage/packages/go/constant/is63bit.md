# Independent review of `go/constant.is63bit`

**Verdict: FAITHFUL**

The inclusive signed interval is from -2^62 through 2^62-1. The registered theorem covers the positive boundary and controls include both endpoints and their immediate outside neighbors.

The author scope covers signed int64 words and canonical arbitrary-precision integers. Nil internal pointers are exercised for rendering only. Storage and allocation internals are outside scope. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 336 fixed cases and 60,000 seeded cases at seeds 17, 2718 and 65537 on darwin/arm64. Eleven independent controls passed, including signed width transitions, multiword rendering and the final accepted and first rejected magnitude bit lengths.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/go/constant/integer-render/review
```

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/IntegerRender.lean) · [Comparison](../../../../difftest/go/constant/integer-render/check.go)

Evidence SHA-256: `216a70cc164769be79292e3e9df42ea209ba36a47b95f42175326c0434d0e100`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `b956226420263f7d0813655f148602876bd7bc6c7f0a0880a21541468c8fa7eb`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `e7a85e29197d63ecbc6cd19268ab94fd5f063a0c83e3b84b265ec0373b8188e8`.

The pinned predicate compares inclusive endpoints of the signed 63-bit interval. The Go fixture checks immediately inside and outside at both signs.

The current replay passed 336 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 11 fixed reviewer fixtures passed against Go and Lean. Excluding the representable negative endpoint failed a fixed fixture.

Previous fingerprint `eb13eed5c28eaa70019b05bdcd1ae2a23482746e8c1544e298ea92d6e680672b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e93a150201bcc9c91701dbfba13fadfed52174119752d8c7e99ebda26369474`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c921a7c50fd6dc44f3af8cfbbf6ed6961b658082cf7df1bbca1ebe8eeaacd393`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e25f883bc19afd39fa1742d20e3d011c7dcdf4f9f9227d224d85e0a5bae33dbf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2144696ca6c061a78c00de7c1ecfa90ac4471bdfa994bd0d3b06166a54fb1bbc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ef9a65b6fea239cdf5f4ae494dfb6b4434ce58574bf80818fac2919f79b63ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b8b17c74dbf25f47e940dd284757c9d71727ca20068bd59e39d4eafccb48447`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5c5b9f5718b116ef5931b49a936a6c829d7a57eff3afcde28a97fed04e871ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5c019ca52004849dc64656f83736e81e96226c22c328d2e506020b47a110b65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ed4171a76feff51341d95c9d2550c89d2b542c10c0d139c192db051be851c4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89e5bd6890a0166d371ffa414869bfe6baed818295752e824740969b203653c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49d3bd5966ae864b038b821edb87faf25c9f778542ada9bc1ec49a81c16bc8e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb29393abe3f25df878535b45d255a6959b373a0f884faf0527d12715e314827`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd300f64ee7471aa9956e67225aa428e14ad47af6f04347ee977d333e50516c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b22944522b273578767a82829478ffa59d050b42b948ce8726cd3e7ea92832f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24b00596d3db0aaa834a5519a085ccefa3a47d84497ef320c449d7ffddcb24b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9be112f4a2ad90d35e543d213847f2259be30101bf730fc89fff7ee5f1cfa75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7abec7ecf7f00c115b82ce646a21a989fc88dd2fbe472c6c592e1911a850271`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5acc02edd296c323842cd510e937453503269a1cd4e5b88d6a8f50ed079cceb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e23ee067e7a9728ba299e77baf4ff1c3990cda6191208fceb8b4114d7d299544`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73438e72457720987094488ff0f8464c9181ae0f6ed0db662776377525ce1b4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `763387e625547f5728ab59880c738865913bedb9639ac2aafdd338accdcb0ade`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ab9dd000ae136b39dba4aaaafdf604253ffc8f1875ade3e8c9c241006b80168`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3c59e4ecd4981efb30d0ac3c873961df15ae9600f77e3d993bd4b81b5a5d2f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f07760ead68dd6a79c6598454c2ca3def99b02c5a62ee8b9e4a4224e32a2917b`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
