# Independent review of `archive/zip.newFlateWriter`

**Verdict: FAITHFUL**

Evidence SHA-256: `e1414e88e991d8e45d5f8248110b956297a30c23fe848d9ff70f7b26dee8a578`

Reviewed pinned Go 1.27.0 `src/archive/zip/register.go:30`. The declaration reuses only a pooled *flate.Writer and resets it to the caller’s destination. When lookup misses or the type does not match, the new compressor uses level 5. A fixed 77,618-byte review payload distinguishes compressed streams at levels 1, 5 and 6. Both fresh paths produce the level-5 stream, while a reused level-1 writer preserves its stream and writes only into the new destination. Codec internals and concurrent pool use are outside scope.

On darwin/arm64 the targeted Lean executable built successfully. `go run ./difftest/archive/zip/flate-pool-constructors` compared 48 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. `go run ./difftest/archive/zip/flate-pool-constructors/review` passed six independent native Go and Lean cases and rejected six altered outcomes. [Independent control](../../../../difftest/archive/zip/flate-pool-constructors/review/main.go)
