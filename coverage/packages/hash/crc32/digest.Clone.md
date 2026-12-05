# Independent review of `hash/crc32.digest.Clone`

**Verdict: FAITHFUL**

The theorem gives the same state value and represents the typed-nil panic. Direct native calls check the returned nil error, exact retained table and allocation independence, including an uninitialized IEEE process. [Model](../../../../lean/GoLean/Hash/CRC32/NewClone.lean)

Pinned Go 1.27.0 darwin/arm64 matched the model and oracle. The replay passed 51,264 profiles, including a typed-nil receiver, 263 fixed words and 17,000 samples per PCG seed (17,0), (103,0), and (2027,0). The registered reviewer control passed. [Comparison](../../../../difftest/hash/crc32/new-clone/check.go) · [Reviewer control](../../../../difftest/hash/crc32/new-clone/review/main.go)

Evidence SHA-256: `4764fa0b1a7089592dd2e7d95d38b0109d58330def09602dd62175eb1d970ffb`
