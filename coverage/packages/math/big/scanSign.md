# Independent review of `math/big.scanSign`

**Verdict: FAITHFUL**

An empty reader yields EOF, an ordinary first byte is unread, and explicit minus and plus are consumed. Treating minus as plus changes one fixture.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean agreed with the comparison oracle on 2,480 fixed and 60,000 generated cases using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed all five registered theorem pairs. Eight independently derived literal fixtures passed against the pinned package and Lean. A temporary fault build failed as described above, and the restored driver passed again.

The recorded domain is ordinary integral grammar with valid bases 0 or 2 through 62, raw byte strings of at most 81 bytes and strings.Reader behavior. The native comparison checks result values and the indicated stream suffix, plus receiver identity on successful methods. Fractional scanning, custom reader failures, invalid bases and post-error receiver state are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/int-parse/review
```
Evidence SHA-256: `f11a67d6b699a5645ebfcbd106f80d1782f786181b24701aa18609b9adfc1912`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `831d36bb800c98c674bb9cd998997080c6bf15039474ecc2ccd817fa775bf857`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f3e352a3bc323c346753e52990f65b7d8ea5ee50a758db1ad7e4ff2dc3884182`.

I independently replayed 2,480 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed, and the previously recorded native and modeled profile boundaries still apply. Previous digest `9151dbd57cdb9119ece00165b3ec899849ec8ff875ee5c06ea25a08b10e1afb0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `776b16a44b31a1c74208d20ed28ac519ae789dcd6d213b33c1cda08dce30f263`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28e686ae8e898091e27a28e0b71c327e6a6835447ea56098fb358326309495f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b13bdcafd9666bf0d0c5b5f8969da2edaf60a57d2e58ca9b1130dec904fa676`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ce31c5cf5fb0004897fadec1a7208454f79de2c49caaef266d4dd2a7fce6864`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3452526a781d307510295d0736ce85f4bf2a019f8b23b673a6f1f2f97b6ac610`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed7e27a1caf52755d0d56d8eb8f0b0b70a3608a2c84a655eee7da63c1ecd8cff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b97c23a6609e9e671d07c0eef956ceee0cd3bd38a327d8a75912cbfc8af324f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f61f0eb0f0ab4181354ea9d26f7e02dc93423504afdc97b10c2e307bc8764e6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9801045a9b19db7d85aa96c28703043ca55bd5951dbd7968fba04105f4a5c45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b5ad9d4c5a293db91d58b11fce1f463ddb20225129380c2eb2fca6997bf8ceb`.
