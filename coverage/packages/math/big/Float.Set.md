# Independent review of `math/big.Float.Set`

**Verdict: FAITHFUL**

On a negative halfway case, 2-bit nearest-even gives -4 from -5 with Above accuracy, while negative-infinity rounding gives -6 with Below accuracy. The precision-zero destination adopts source precision, and a self-set clears accuracy. A forced toward-zero dispatch fails two fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed 4,536 fixed and 60,000 seeded cases using 17, 2718 and 65537. The scoped Lean audit confirmed all six registered properties mention their models and have only permitted axioms. The runnable reviewer control compares five independently derived literal outcomes against the pinned same-package overlay and compiled Lean. A separate temporary Lean driver build injected one plausible fault per operation; the restored driver passed all fixtures.

The registered scope covers ordinary initialized finite, zero and infinite states, all six supported modes, and observable receiver/source behavior. Exceptional exponent overflow, storage capacity and unsupported modes are outside this scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/float-state/review
```
Evidence SHA-256: `50d62ab3fd3736cb5a146f8fd2002c42e8f2a865f9e9cf49fe02018a9a36e79d`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `70ab96d14d863478d5e96c475b525732c181ca6e843c851a2d215332c0baf233`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3fef985a4b4f24801acc32d5112fb677eab57dc9f9b782ad9f8c0866a4f64158`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `667067c1c14610eb48b813f84de04dbb74c13a0dc2a208c1af2add7334f0a458`.

I independently replayed 4,536 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The independent control passed its fixed fixtures. The scoped model, Go check and control match the reviewed files. Previous digest `a7375adb0b68528feaece28310b584828ea2fcfe5e9a166d06a7d5a2054f2c9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `604db0b9ec5132e3e15257dffbbf3da20abbea56e6e5232fb23c6d9aceecf6da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da0becdc5b0c3151e25109c653d73aefc44db8e497b330d8264c066a333e3a6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d98a41c9750a8a7dcac30d4776598580a5c0782e9600a7c514b6f9bfce21bc81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3be3cde12e2ffb48e5315f0ec86d721398875d1a821303a3b14884716cdb8e43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71304a8bd9af208ce832895b117cee0d46661f725c0fc440d79efdd45ffccb54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8aed8e6273cdf8d6f3c79cc7f2a0ba85f150a61a5f51d83690439d7b3f2e0e83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `661ea39b28669efe0dab9925d3dc5cbc11480f16a4e945c1634cdabe46087821`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0bd5fce1dc3ac9f06ef5a9ce1adfe05b6b9ff84e2d3551904445c28c4690e994`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b80bc4a3118ef40dee7c0dda5cdfe3c8dcc815c885839e6814794841146a29ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13be9e1168264feb72df0a8054e6abe51858b5260e41c8e4bb37265b6a11521b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39905d4797fa04cc419aa2d08f3470204228e92f3749fce47957149c77e5e35d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0646b859f70ef560d424ac9a7bcff23b8204a369c9b4e224d257f42137e34e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e80c1c7226a3e321a1f7ef1417cb2cb567efed993cd765eb9db0db0e82aa609`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9865a600521ca717a4d8d7faa12bc8acdc2e5c393e3fb238e2e23eefd8d42fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4feac524d512a0bdefde6905dd4ce118a169ad185cae0811cb0bdc354349ea76`.
