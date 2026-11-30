# Independent review of `compress/flate.dictDecoder.availRead`

**Verdict: FAITHFUL**

The count is the distance from reader to writer. The theorem reconstructs the writer position from the count and reader under the source cursor ordering. Independent fixed controls include equal cursors and positive unread counts.

The scoped Lean axiom audit passed and the pinned Go 1.27.0 and Lean comparison replayed 991 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. The author scope covers nonnil decoder state with ordered cursors, legal buffer geometry, and in-range mark counts. The model represents slice origin and geometry, with backing identity checked in native Go. Panic text and concurrent mutation are outside scope.

Seven literal controls check both pinned native Go and Lean, including nil versus nonnil empty views. Clipping write capacity to the visible suffix disagrees on 3 rows. Wrapping the flush at capacity or allowing a write into spare capacity each disagrees on 2. A separate same-package overlay checks bidirectional aliasing and failed-write atomicity on one stateful trace.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/compress/flate/dictionary-state/review
```

Evidence SHA-256: `b74733c595c6a17a4f268ac097140a4398e613a527fc4a0eb5b50c0fb385eb73`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f0fb1e2a4cca7c69c59b6cf2b85effc3f2181a29baf4a93a0519a2135ee5fb5f`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5c933bb89bed225b131f6886090d479292b6c0319c76b2aa3deb9176889699de`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0f5404a8d45c381abcf508ab7ee72ba816daaf46e82dc164baf73755d6f7cf96`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `876f1ebb6cd674a67a2772f3422c67c2319bfcee3f025f498d7bc262b5060ac4`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `85612077adef7957c0ece7d5ed10d1c1cad913b063b98f534c7481e388a16b33`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `51de63e92e8b0231e7578b1b0076fb9ea0d241e5dce417ad3c226ee0a8b4bb81`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `dc77b174da87fa6fe6b7ab8e1c295176caad5baf60a130aa13911f375e938e81`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `70f7d3cfbb7350182d49ee8903fb429c4bb24502a0e2c3ce26550cabddd98979`.

I checked the pinned source, Lean model and registered control against the previously reviewed scoped evidence. The isolated Go 1.27.0 darwin/arm64 comparison and the registered reviewer control passed. Sampled runs used seeds 17, 2718 and 65537, with case counts and distinguishing observations recorded below. Previous digest `13a3bbdd3f18d6710301a534d24944db2e9f36fff13379c5d61a746f7b002341`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6dc8779694e86a00a83face3839b886e8304673ce1a0ced4af594c199fbb9063`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72369c691e22726fb117342a6be0d8a080a3dbe6a0fd6426f3caa163d3398764`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f72604d9f51a191200da1643755d5efcdc4781c149ab3b1c967fffffad3216f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02e1fe55676bbabe4f6efd8caa0d31ed0eada424f236281f91696773a6f8f24f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cec8dd2909711cfdf496d15667d971216bfabff4d0a8e5743bc45d2e86b154c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c01cdbf6c9ab6ce047e5396428367b4f44a01c51e29c9acffbc9848f0f9c08b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad014f1ad38fdda33cb5dacdb6a10a7eb00c2f57cb237c927e47417d5db80fce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff5a31408703d7b4423849e087d9ad2c79be6433b6b0e0751af6ed62c418a8f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad23b435519f83042ce4ff66ce948e45e9ca7e5522e9d2df720533d720f02044`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c03fd97230b07cd7da0b3e0b2949e815bb1e607690eb87a4d8864022a47e910e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8c15a49306a5779d4221bad88bf14fc0d86e84a79b549f5278c261134448aa3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02e6722f94f5c6c7799c3f8f467c47032438b0f0d199d2c946df498dada5b014`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34fd8f197dacaf63116b8122b7b84ac1502b8162eb63c18031ec1c0a2e6773eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f982c209c440f8323b9dbc8aebb8e19374f38e2596e2c341105af0d4abefd8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48006f7a5330b22df726e0f1109e703b3cd1006942b7f6d5caa4b612fab4602d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b50dd128f2f7844437d8649c1fb871fd8021ba22368e4203201d5c6000575828`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20bbe0e1cac835f35230f4aecbd8277324ea7730ba2e3341917398726166a4ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe8a8b185faf290d9f03838e129e54dd3562339c762d324c55c3f71a5c89b4ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d63eee7f9a616a63383106aec40140a6cfbee4d9176a62647942480bdff7e2d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eed1085f0adf8a7b91641ee25d89c6f5934781062d135603f89c3a7237e488c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79b8363e954c3a2425302fb2bff29cb6ea1d158e4002f518a7fd111250b7e742`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a1dc4c36c6ef71beb35ebd1d12062a3f40a0860683fe61582a9c380df5f8bb0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb20b31ded425e275f87d435c84bdf9c853fb902527c85968d5dfa65060e97ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d495410114e047e46c470c2b2cc77addeceee388b4ca629577ca32469d102e66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `202606050b3a556232ea1d4ef34650d623ae6c3726f31b3a5340f16a29f57127`.
