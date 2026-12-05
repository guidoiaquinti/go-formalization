# Independent review of `slices.choosePivotCmpFunc`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/ChoosePivot.lean) · [Comparison](../../../difftest/slices/choose-pivot/check.go)

Evidence SHA-256: `2b308c2b97c979edcc51f4efa27912a1b907a736936ab0d5f1071b9e7b88fdf9`

## Independent review, 2026-11-28

The comparator trace observes pivot candidate selection across the ninther and each median. The control rejects delaying the first ninther comparison until after the median-only pair. The native differential observes early callback panic, skipped callbacks below the threshold and unchanged backing. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `3ab4ec04d4691882a371e2e2e10d96a23f20cc359b9af9328230255248091b8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c628a699c4cdcde53b33a52782df865810b03bd0991ac96fad9d45bb25a00bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4747d20d963f2735a9c5b5bb3e4f13e80d510583b328349ad69673caef44ebcd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ff6b3ce39945a925f7035fc9ad47f36061688403ee620b129230aba0802ff03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e367e4014652d69943f3f8966410e5b2c3b0b283890b6a9cb3f03663bc34d95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b067dac272ab8f16add52f8b3a2530ce9efec013613584bd7995594b2acba5ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e9c775366301fbeaaba8b8799c5ed06f3b44472d8f3eae7dcf60dc7ae2ef3f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6ce70c824b11506a3468702f0b040237aac1644343a60dfa830b55f5646eebd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `324cc7392981f6b0efc066ea7e9a9776aea5f6457e3d6eb5b6cbf111f835d293`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `996731c0e15d77f741e53c5f9d25a9b0132dd3f689546bb1b147b360804946b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fb7a8343ae7ba93d0db8e6593dc3d0db514f37061916cd1b9447c4eb71af08c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01ff89cb769263c31f32a99740cc3bcc640ac65933513ecf4b540097d7e623b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05e0cb3caaaf89690b16177a6ac4d106b6813e2792162d80db1f82896f5348d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50e492bb8d9f4576c7ac1aedeb3344b42c8ac63cc1ebb50c9e9673071968ce26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `026f70c1a73b6866340770bf1cb1cad9d333c55f64e0c2073c1012c9331fbf30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c391dc6ceb3ff25de2b555ad451c1b2ba4d80616db36266886073d2dca870b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b5a7e8a4e671d907507da0ca350165c3431a109d93acf31947fec57903d78f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ce5a3b03e1012119fa5fa0425500b50a68d6496fcd403d4db71808e04ba08a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5050440827372022454946cb9f2a4f62f6ff7f7fb2e06266d74013630e18cfe8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `067a799f9219781dd790156e982fd965abff13db9a43109760352b3ef74ead86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee3c7adfa17f1be77a6452011fb30f04cfd2c5e422b82c8ef9cde9fa9e400292`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18893aeb39b7100416cf0cf0d01e5920bae021b47650b8bbaba6144b2be08433`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c972244f41637c7d5921d95503b33cd6967530a1578b8b0955bc8ef148a27636`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2aee62fb035d2f78844f58dd79c5891ded0831af769bdb60e0a4d1c04e16aeaf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `371e806feb765915cdaa7334117722a259af7aa5d49f04286dc31f8e443e4cb0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e7c8d88fd57e2276a983922a9d86a321a4355a4cbe60f6c628f3793d66c1365`.

I checked evidence commit `29d1fe4` against the private Go 1.27.0 helper. The model computes each quarter index from the same truncated quarter length, skips comparisons below length eight, and uses three adjacent medians before the final median at length fifty or more. The shared counter records all exchanges. Zero exchanges produce the increasing hint, twelve produce decreasing, and other counts produce unknown. The comparator case hands each nested median the accumulated invocation count and preserves exactly the completed callback trace when a call panics. The backing remains intact.

My `go run ./difftest/slices/choose-pivot` replay passed 22,464 boundaries and 20,000 cases per seed 17, 2718 and 65537 against pinned native Go and compiled Lean on darwin/arm64. Seven independent literal fixtures also passed both with `go run ./difftest/slices/choose-pivot/review`. For range [3,10), an ordinary midpoint returns 6 where the pinned quarter-based position is 5. Delaying the ninther past length fifty starts with pair (25,13) where the real first pair is (13,12). A descending length-49 witness exchanges three pairs and reports unknown, whereas length 50 reports decreasing after twelve exchanges. The control also checks no callback below eight, the three-call threshold at eight, all twelve successful calls at fifty, and a typed panic in the second neighborhood. [Independent control](../../../difftest/slices/choose-pivot/review/main.go)

The native observations cover valid ranges on int64 backing and scripted non-mutating callbacks. Invalid bounds, arbitrary callback mutation and concurrent access are outside the registered scope.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
