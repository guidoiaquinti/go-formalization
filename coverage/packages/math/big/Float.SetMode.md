# Independent review of `math/big.Float.SetMode`

**Verdict: FAITHFUL**

Mode changes preserve magnitude, sign and precision, and reset stale accuracy even on signed zero and infinity. Preserving stale accuracy fails four fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed 4,536 fixed and 60,000 seeded cases using 17, 2718 and 65537. The scoped Lean audit confirmed all six registered properties mention their models and have only permitted axioms. The runnable reviewer control compares five independently derived literal outcomes against the pinned same-package overlay and compiled Lean. A separate temporary Lean driver build injected one plausible fault per operation; the restored driver passed all fixtures.

The registered scope covers ordinary initialized finite, zero and infinite states, all six supported modes, and observable receiver/source behavior. Exceptional exponent overflow, storage capacity and unsupported modes are outside this scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/float-state/review
```
Evidence SHA-256: `9037cfacbc3f2574e0e9b0aa75d3018823245a63d0c8f2bf78e321bbe7fac166`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a6aaa194518d1e2c1345d3bb8b49b9bbe76404c767272e4f391d381e72e4ac17`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2daea145288b439884151f2a352666b817e6478c7312dfab9209e135e9cbed89`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7c16a32224ae6cf4d66e1393bde3d3e4201dc7eb6ebe7e2c014fac8da72f0d8f`.

I independently replayed 4,536 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The independent control passed its fixed fixtures. The scoped model, Go check and control match the reviewed files. Previous digest `c3695748fb9480f47d73ba6abb8266e9bd1b432374e10e803c5c8bd2d63d9e8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42800bddcda19de75673a6c88f61f16a9b9521eb9acd5379c2ac9cd2c1444750`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `425bc48aead461ed3b5d4abe6d3946db18f7f219de9dc7542bf8d35d6ee76e85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65cb306b5d35bf6ca47449a218f7981f3ddc323c3cf7ca68879c25a70919be11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ab83798ec785b1f382c00ce499ca727c46f04e04199499fa0efe7903e07469a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35f7b49e24ad1dd5e5f1db1c90df2c7381213312c996e5af25844a23fff53b0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c618012d9590e47502e75e89d465b54455e4d9b2ed0958cbec836c129e7137ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7e23c1022cf884516603db5f712b75e660d91b9bdcc5389d768819d7567a6b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b00c65bd109ee18a154770b7835e8567a1c7f616f66257c60c30ab040cf8d8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d37b079ed3e11d2fb4ddda8baa449956ebfcaf6047364e341578fbd7d2f6cb90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e928df69632a3ac212bea7bab8322a407a118e2ded6fc23545cc052f2ff58b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3347ed04a4b1665783d57d3067ae383abbe6237ca384faa8f3fa1e927d048e80`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b83b6b868f61fab897d479d19788672644167bcbbf72a09563625c52a3939756`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f54c931d632263fc2c3988a2bdecca0914c79ab674bb9c9d403e8bbfa323708`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8a6f9716661ccec376e55591d123c0f78092d7bd0082ece8d660d41cbbcf4d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b18f02cd3814d2ef741afbeae0300705c7d30bbf6cf7ade48cde50cf2d83fec8`.
