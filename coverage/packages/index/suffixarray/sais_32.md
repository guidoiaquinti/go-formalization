# Independent review of `index/suffixarray.sais_32`

**Verdict: FAITHFUL**

Reviewed author commit `603afa3` against pinned Go 1.27.0. The scoped theorem checks the suffix array length. The source returns before touching scratch for empty or singleton input, and explicitly writes -1 after induced sorting. The native overlay checks preservation of the input, spare backing and unused scratch in the trivial cases. The Lean model captures final order and the scratch marker using lexical order of suffixes. Induced sorting stages and other scratch values stay outside the model.

Pinned Go and compiled Lean agreed with the direct comparator on 9,855 fixed and 60,000 generated cases on darwin/arm64 at seeds 17, 2718 and 65537. Twenty-four independent literal fixtures reject thirty incorrect observations across three scratch geometries. The fixtures distinguish repeated suffixes, prefix ties, high byte ordering, integer symbols above the byte range, and nontrivial marker invalidation. Tested texts have at most 64 entries with sufficient scratch and zeroed output. Integer tests use order-preserving byte offsets. The scoped kernel audit passed.

Run the [reviewer control](../../../../difftest/index/suffixarray/sais/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/index/suffixarray/sais/review`.
Evidence SHA-256: `351a812b13a644818e03d111ce690088ecb507894cecea51f6990ffeead8fcb2`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ace7546fb12c7705553ee3efe2283ec019cc4fe725d82b6eaa5f509736c1661`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `324dbcd8165f07813970521b9b27cb83ed79b517ba80691ad0db8f47c62817eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0af359ce88377252ea5e6347668206a7b6c512f1bf72ac115f3e32c64a0b2641`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe2e58248906749b2c8849bd7523718c3ebcd2b79a9d7dea77b8a395c7b1f930`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26ab679e4257e675f98166548d5343843f005dfc342d95751cbd243923b6877f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `adac4ee8cec99218684ded90801c3e349d0e1d761df68ddb7d7ebb33f6dfadbf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da9c9b29d2efc0229af351a920e6e08f01202489466fec5874b8c2571dbf8002`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b01c299decf7ae5581c50bf02c6b0a3f314700bcd3b2bd301a0db65465cce318`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model returns unsigned-byte or nonnegative-symbol lexicographic suffix order as appropriate for int32 symbols and records the native scratch head behavior for trivial and nontrivial inputs. All three scratch configurations passed the fixed short-text, repeated-prefix and ordering controls. The model abstracts the intermediate stages and the remainder of nontrivial scratch. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 9,855 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `cee375562874d6c110b17d4f79dd5ba6bd98784d2f0c186af0ca6a0b38d7ea7d`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
