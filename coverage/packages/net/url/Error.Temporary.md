# Independent review of `net/url.Error.Temporary`

**Verdict: FAITHFUL**

Evidence SHA-256: `3a3a2dc230097e9f3e75da00645a329a869225fc18af005dedc53dc9f45de735`

The source tests the Temporary capability independently. Lean returns false when missing and preserves the callback’s outcome. The native control calls the concrete method.

The current replay passed 3,325 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 5 fixed reviewer fixtures passed against Go and Lean. Inferring Temporary from Timeout and bypassing a present Temporary callback failed fixtures.

Previous fingerprint `5982889c78ae91bcfc4e26a4a160930920160fe6330939849da5c52a09968db7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76930f947cd5dd3ca7fb3bd8d789ef116e232b45e08120b28ccb19f7b113bc38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `abfdcd380c1e1c15d3fea7a850bf2c1d35564ea2c6397e99d7a51f5db3d2d2a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22ddda06eb2b7ebff012929e3401f0ad20e02e3e43033d86d1d81df6ce6ccce3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `300f054fa90ef09470f7c8a148c6904e7ec7914b5d1fb4073ee2d3441d4aa672`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7712bbc01a2f3d9c7e879b5ad665b7193d474b97ffd9318038293f85dca991b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `255af512244052f5587a6f4613b1feeaf3cdb085ac3587cd9653449f44056e57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4bd583cd2e8335f6c7c5b04cbfcac883c3cefc38a53391dd99d9ff97174d2b3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe0ac03008ce10919f622ab5e409de5de2e5b6c4a7b4950d9f44bad3e13a3182`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6f5b21bc2fd3477b8cddc371be61ca3f0ec630038a81739b159cc3066626ebf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c3bf5ba330812438cbc11e23f7530e20a5ebc7c819495e5799318f8dcf85d7e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78c7cc748c98bd270df53368c8809d42085a3aec7ec36ec06ae827436ff14fc4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82c62bc80d87963d0ebe48590bb171567a6416bd126c349d8be5b928bc1567bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c06e93af70f05bf759c7354162619cf5c5314379a08a5b1d7aad4cc471ab62b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f8aeb61bd881f0ecaa070773759587248b3393de1be6143997367cca6a52fd0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18f208c9ce0065b20a8b46c910ee738ec65ac5b50b5bd2ad6f234d23349b08e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `601524927dff64bfa35bd95b9e4d4343c2e46af81cb2ad8fea5ad74801fdd861`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9001443db8757225d0493029567c59e713097e23a05eb8c16fc8430be401473`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04a006c057078561a4cb5ff67bbafecaf73c0df12a0c28249a464bfe8c312436`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc482ca7abd9e236efb50717a4e12a6039cdfab199eb731803f5f7387e3854b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0a57cc291e4a54ecfd81a8324f50c8c3d6df4ce27a36a03e7e8d7f20e0d9fb8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac117e341856c09332f9b3198e48c17cc7d1c490023b44a41ff73696ae0d7add`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c904aa6dfa8ad339fe3e634574c04504ddb8f92dc03066ff1c4a3d3640c59a4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8eb80757a553ea49a889aa2ac9dc901241a4326465a89c8d94549c72be6cb81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17eab01ee3f2f6e0e865d27b4c21a95096ab415bb97543ee99a7aef02116737b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85854926de8609a7b9d44e0b7f5bf9a6f291ef802431514d59132cdcd5ac34ec`.

I reviewed evidence commit `de25499` against pinned Go 1.27.0 `src/net/url/url.go`. Pinned Go asserts only the Temporary capability on the immediate error interface. The control distinguishes timeout-only and temporary-only error values, and native replay observes callback count and exact callback panic identity.

The pinned comparison at `go run ./difftest/net/url/error-methods` passed 3,325 fixed rows and 20,000 sampled rows per seed for 17, 2718 and 65537 on darwin/arm64. Five independent cases passed with `go run ./difftest/net/url/error-methods/review` and rejected nine altered outcomes across the group. I regenerated the Unicode quote-print intervals using the pinned generator and obtained identical bytes. The underlying pinned strconv.IsPrint and unicode.IsPrint agreed on every code point from 0 through 0x10ffff. The scoped kernel audit passed. Nested error rendering and callback implementation remain supplied model inputs. [Independent control](../../../../difftest/net/url/error-methods/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
