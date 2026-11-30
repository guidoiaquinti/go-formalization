# Independent review of `math/big.nat.sub`

**Verdict: FAITHFUL**

A shorter left operand panics before the destination changes. Equal word counts with a final borrow first write the low word. Suppressing the post-borrow write changes one fixture.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed 2,700 fixed and 60,000 seeded cases using 17, 2718 and 65537. The scoped Lean kernel audit passed for all three registered properties. Five independently derived literal cases checked pinned native and Lean observations. The restored executable passed after the injected faults.

Scope is canonical magnitudes, valid fixed-length addTo windows, and the recorded exact alias and separate storage cases. Native compares the logical length, nilness and observed backing. Partial overlaps and insufficient windows are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/nat-add-sub/review
```
Evidence SHA-256: `2f6037f805c26c4c4fcc1e1063e0c337cc227e6706c987a15ac1f1920a0c3aba`

I independently replayed 2,700 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped Go driver, Lean model and controls match the reviewed evidence. The recorded native width and input limits still apply. Previous digest `62d1913b285c024f0231fa426a07df03a4b540a7d8bb89acab572287d14bc9e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27179642730de67190de07b60e6cfb2446c54805a758d1851f9b49abbc9917a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d238837ad9fd5cd880920788e7037e3d21c6190605631d30f99b6e6b772aa667`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bf0d690750345f9195d5ec13b4c6f9780b43a78a8077e1a367fa53addaf9e7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec9288056bc70e38aa2b3ca6f54bef8615093788db7906f2357958986ee6e0cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64356ae89d1fe9bac5cafda3b7a9fb9a4fa4b11f280b29d51d0ae4ecb8bdaca5`.
