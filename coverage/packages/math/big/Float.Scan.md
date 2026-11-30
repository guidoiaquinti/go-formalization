# Independent review of `math/big.Float.Scan`

**Verdict: FAITHFUL**

The pinned method skips leading space and calls the internal scanner in inferred-base mode, ignoring the supplied verb. The native bridge invokes the direct method on an ordinary fmt.Fscan state and reads the tail from that same state. Independent literals check an exponent-bearing hexadecimal prefix, whether a hexadecimal e is consumed as a digit, rounding ties and accuracy direction, separator errors and unread infinity text. The negative infinity spelling leaves a signed-zero receiver on the early error.

Pinned Go 1.27.0 and compiled Lean passed 70,560 shared rows on darwin/arm64, with 10,560 fixed cases and 20,000 generated cases per seed for 17, 2718 and 65537. The independent control passed six literal fixtures and rejected six altered expectations. The scoped kernel audit passed the three registered properties. Scope covers fresh nonnil receivers, ordinary bounded ASCII and the registered scanner profile. [Independent control](../../../../difftest/math/big/float-scan/review/main.go)

Run the control with `go run ./difftest/math/big/float-scan/review`.

Evidence SHA-256: `f353888eeeb7e1bec780ad4b5c2529b73135e5800ce9084dff7d60ed653cdeb9`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `714d6ac2767d336025165a15498e6fd8365f606379f2786d110c5af3c5622e28`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b25a165ff6eaa9d35ff6acf5218a24b286e8c19f25b975eb0583389249555e9e`.

I independently replayed 10,560 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed, and the scoped files match the isolated evidence. The previously documented input limits remain in effect. Previous digest `1f6ce4010d6a9a53b2ed98fb7f246f6339efb3fa294ce860143cddac37a66013`.
