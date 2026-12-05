# Independent review of `hash/crc32.digest.Reset`

**Verdict: FAITHFUL**

The source assigns zero only to the checksum word. The Lean model preserves the abstract table field and projects nil as a panic. The independent control resets an asymmetric checksum with a nonnil table and checks that the original table pointer survives. Clearing the modeled table fails reset_clearsWord.

The shared comparison covers 51,264 profiles per method on Go 1.27.0 darwin/arm64. Sampled inputs use PCG seeds (17,0), (103,0), and (2027,0), alongside a nil receiver, all one-byte words, and seven word boundaries. Run the independent overlay with `go run ./difftest/hash/crc32/state/review`. The claim covers projected receiver state and buffer behavior. The update algorithm is outside scope.

Evidence SHA-256: `b47524e218fc8162a2574feb7b20b43395c7325616f1dbb70d0b2e46cf588b01`
