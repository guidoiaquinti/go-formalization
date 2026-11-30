# Independent review of `cmd/compile/internal/abt.T.Copy`

**Verdict: FAITHFUL**

Pinned Copy duplicates the tree header. The model preserves normalized contents. The native harness also checks that the new tree handle shares the initial root and that a copy insertion leaves the original contents unchanged. The fixtures reject a dropped copy on two rows.

Pinned Go 1.27.0 and compiled Lean 4.35.0 matched the map oracle on 2,880 fixed and 60,000 generated rows at seeds 17, 2718 and 65537 on darwin/arm64. Three independent literal fixtures check empty trees, present and missing keys, replacement by a nil payload, reordered insertion, and repeated exhaustion. The model covers valid initialized trees through their normalized entries and opaque payload identities. Private AVL geometry and concurrent use are outside scope. The scoped kernel axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/abt/state/review
```

Evidence SHA-256: `a0d5d095f265df82c23cd4a8105f23a49d02d3b62d023f89e203fff03ed3c128`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d7e6ee6bf0cfd75ca9f7e564f67363989ead493aa223a834a3e54470a228da5d`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8fe9b10028f6a9511cff969398b68f66457c1632210ab77ebf41ad2a2c4cbde3`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6f00c56eaaceb44e2fcb42b4fd944e80859d08e3236604679f9e2c537b2b8b18`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f58e14a6f133db3e6eee7f0bdf5f7972e62cf75227768ea90a75081a4664cc22`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `08f81d6b554a385c01b7a59567271dd1d843c20f5c5d16127882bb021bcaa63b`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f6adee1565922ebd18d8a3ced4e496f508cc97dde84f899eca3826b4f1fe0270`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `6a6bad404691f15a066fdad7cd065e4a68492c377b3171f92ed34768f6958bcc`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `c3f93f215db8379aac1a401927eeb61e5599d07a79c98c30c8c4fc994707392d`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `872bfb9323ff31c26de0fe4bff577f76b24ce394f00fd716a00cdfbcbb105c6e`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `fdf1d5cd0b086a61552d51a51d5f42e6535beb488868e275974f23f366106849`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `0542ac9faaa82c13a4edc8fbb3c407fce3f62ca1006711f977e4afa81e9d3d8c`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `bc433a6630248ec16ee514b5d8446db9ecbbe921e9f16d35b40812d3d096d445`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `c850e6dc07f640a392695a0d3386397f79f0456bb3d287a07de35e4da3a07c7c`.

Go copies the tree handle with the same initial root. Lean captures equal normalized contents. The native observations separately verify distinct handles, shared initial root, and divergence without changing the original after valid insertion into the copy.

Pinned Go 1.27.0 and Lean agreed with the independent oracle on 2,880 fixed inputs and 60,000 sampled inputs using seeds 17, 2718 and 65537 on darwin/arm64. The shared control passed 3 fixed cases and rejected each of 8 mutants.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f236671f2cc6060d93015b4ae9753eef7eb498e4455e400d4bcc77767d5e41c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18532436cab5cd06e45c7a8febed078f8631bc29603423c3d820713032376332`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d41d38b851a97c32217446abe3cbb7e1f618cdaebc4293c93adfd5ba5dda78d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d76a0b0749ab9f8bef9cf6f59ae172e305331c28dac6f9bdaee60ef317419f99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `826eda7f11e3a73a2d4a64d6a9de9cd87d4ce5a45fd54cabe864ea13b59d2d4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a9768f8e3c13ec282d0f9978d74a038cfb396cce809ee47e813f57156eea712`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `204e1d9af751c1bcf5998bd999c3d1064d12ed5c1e7845d866e8c8b35909b81e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9ee0c695962460fc8fb4ca9087a4ea303e9acea7ae780da33c3956a6fe2c213`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `409f61837184148b7afb1108f29d97ee96c0dbabb55ab1af4d77e9cb3d5c0bd5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91a28f96e57ba0eec90948445a8799e91412cc4922b0caa5db90811b0010fba9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa07ffb254e21fa55b77662c911fc12874591d0f3ce415569a75497f6f4155d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ca7e809c638a77d336d737b5c2416034aa69e9b222a4d080918228c022afa16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d2c549fd86f1e828ee2f1f5d00fcefca850a99990b2160117470fde75bb85d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70a23971c2f8589efa0cbf99e423425970d347968901115362d69d0c9ea07e55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49c1aad514a2cceacbd1824d23c59f3b1d05dba5cc38565519ae7b008da2a9c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10fcf462bdb251f985ad5a423e004d81cec87139a8aa718518081d9383c4a47b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1eb3614ebeaf055c3031a4e179ab3e81b9a3de24dc5595c745ac53f0ceaf579`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ffa04d007fe4023c7b237defa8aa82e1ccf4c9eeae60765f978fc676b3031bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64760b280e6c3649afb36036aaeb3c9311c02dd76e6c38231efade1957ba19e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3722859721724426a47f561e9d8418138e420dc4796d23373d9f4e525011e1b6`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
