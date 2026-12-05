# Independent review of `math/rand/v2.runtime_rand`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/RuntimeSource.lean) · [Comparison](../../../../../difftest/math/rand/v2/runtime-source/check.go)

Evidence SHA-256: `e4dc4e47b91a27900dcba6088b1d0dcceedc89debf7bbe11678e64663775a2ed`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c79413770b64fafe3fbbcc59781f2bb4904dd20d1e7f252f24796b0ddb6ea903`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5e9eb884b5477f9d1b5c3259ea488db01262b2526251af24676e743265e62922`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ab6a7076f72b2ecb14f41276702f3076b68e6e83ad991eb3760a4156ba7a727c`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `84f8e87159febc489a6ec4eed699df1f37d825f3d43bc07d3483b8b5dbca3971`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `62c8bacf6c8ba6165e9081a559804ddc7b02d4a38434d09967240e267a984d2a`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4f542d6c9559213bee349c727c7b911113c8bf5e16a33dc1231ad45e96d87686`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `6d67620db225a4c08ed5b557aeb2c0b141ce4d62e7d212f20ab26a6a0f88deb3`.

The pinned link reaches runtime.rand. On the current thread it consumes one word from the initialized ChaCha8 state, refills when necessary and advances the stream. The isolated Go overlay initializes a test state while holding the current thread, then restores the prior state before releasing it. Each of the 60,075 transcripts agreed on every word and on serialized terminal state. An independent public ChaCha8 oracle, anchored by two literal words, agreed across 16 fixtures spanning zero draws, refill and reseed. Shifted words, a duplicated second output and unchanged terminal state each failed all 14 applicable fixtures.

The differential replay used 75 fixed and 60,000 sampled transcripts at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0.

Run the registered control with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/rand/v2/runtime-source/review/main.go`.
