# Independent review of `index/suffixarray.sais_8_32`

**Verdict: FAITHFUL**

Reviewed author commit `603afa3` against pinned Go 1.27.0. The scoped theorem checks preservation of the scratch head for empty text. The source returns before touching scratch for empty or singleton input, and explicitly writes -1 after induced sorting. The native overlay checks preservation of the input, spare backing and unused scratch in the trivial cases. The Lean model captures final order and the scratch marker using lexical order of suffixes. Induced sorting stages and other scratch values stay outside the model.

Pinned Go and compiled Lean agreed with the direct comparator on 9,855 fixed and 60,000 generated cases on darwin/arm64 at seeds 17, 2718 and 65537. Twenty-four independent literal fixtures reject thirty incorrect observations across three scratch geometries. The fixtures distinguish repeated suffixes, prefix ties, high byte ordering, integer symbols above the byte range, and nontrivial marker invalidation. Tested texts have at most 64 entries with sufficient scratch and zeroed output. Integer tests use order-preserving byte offsets. The scoped kernel audit passed.

Run the [reviewer control](../../../../difftest/index/suffixarray/sais/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/index/suffixarray/sais/review`.
Evidence SHA-256: `2d4f29196a41002f1955b92a048df1681d985a30b5e3aaf978da666ef62e2425`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `625cf6c7f23bc9fbf3896a84f41ce86d76f4c67d5594c18938430bc47df404b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a401d48858913d37a8941d8a948266e007b6817bc281871f8f6006b9fa51ea3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43aed333edd74e3753dced9125c61e5702877ce8c85afa4ec2ba63b4dbdb32b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10c8cddea3808b0d39eada526b83c781df593bba475baa661a1f79a658cf0255`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58157226cf62418c11467094c2ab8190e49913ff812a056545267eb57b563745`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1ce0806dfcb36e48afa7e622dd941b7b8cc34a9de694c2126a0b00d72c204c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63d082661341effb7abb5de8a555f4843ab6cfd52eafb940bb6d80abd8b2223c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da1e714481492b907c424914ed0cb37934b965d4796c87a311b55c832f9d8b00`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model returns unsigned-byte or nonnegative-symbol lexicographic suffix order as appropriate for byte symbols and records the native scratch head behavior for trivial and nontrivial inputs. All three scratch configurations passed the fixed short-text, repeated-prefix and ordering controls. The model abstracts the intermediate stages and the remainder of nontrivial scratch. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 9,855 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `45fc35cc885ea9cb377d43864f5474297732fc313870af1c918826eb3ffb6200`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
