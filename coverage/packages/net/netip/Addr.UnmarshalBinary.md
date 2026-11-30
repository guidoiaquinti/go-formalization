# Independent review of `net/netip.Addr.UnmarshalBinary`

**Verdict: FAITHFUL**

Evidence SHA-256: `a652083606cade54918c93feccd73efa5ef2bfe7c248520366ee06d71eaa7df3`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `653619aa653438e05f60a3ac33ca93ec76596c19336846defa4017d391f20ad6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `569d6e8d3bcb24e9a3ecec9b7eed3ce1dce4e7abcb3685db2edbeda57634ccca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f9aab6b274107b256c4084faa84857bdad46d1786c8287af8ab2bf1de35562b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c8ece3eb85252564ad172d5153800547b31d9056bb5c3188a11ccd4a2091e3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9812bfdd39721bcff80182afe9ca2667907f395d247f923e9d1beac29813f99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc9abd3001646667fd3a795de96c3bb680b88a30a33f36f84bb67d604935f575`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26fad06b7e8feb2a28f2aa96ec244933a9aa7949e94f444377843d7074820b9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `820f9e676d774492f5a2762d77489c7c36a978a273e9b7720d630d1db3773556`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f4220a11ffe0b1b9133c9845e318cadbb8b8f6563db1f37515cc1ae3d533657`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d9d13b2267f3f5db53ba35af7fbc37f9b6efd72b2f833e3a7940392c8058e51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10cdb44b067a324e9efcb02d7c3c37d4d2178a076e58612e2e839b3aef9a097f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef4c89c7d4b8795855d5ef97ab6c70b939d05aee83cc207138fa68c6b9969829`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c509acd2aaf485b976622116b3916471ad2501a6671d98ee58bf7f4257a3d7ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9ac0fffc7f701d3ada503f87ec66ecb7110bc197c744df146ba753e2affa2d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b9798dcd5cb61ec7032c00a032f87a235dddfba6930f7312fbbf4dc16d2a9ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39983dd5c05581f3dd15ed7231f1e62a17385239578aeecf053f6fca6f0f2f26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe018ac48b1d2896b968414213e058ab74c345ca90814ebe601c6a617634592c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad025a19136e1f122f7e23b84f977ac3b3490f8bb890eb323104da962512a119`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3bc483bf3b11620735a86b213f694b436592709e4095e59143b01e944aafd677`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d367d08f05ecf5939018cca8b57e167863e1957da260279bb0846e4b2eade0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec6839f9a9504e013f87a8a4b7b90f52d5992709b8ecf94c396963988025386c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06653eb04aed35d30c518d18b0e937da057596eb625a7fc6c1236b17ffc46161`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `716f13af6f519b177c8fa13b4944d3c9b72e98aa898f5000f6889deca817adc3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e61e7ce84e1a575a92b3507f1f9aaa05a1b0edc7c5a522f352b238fd2a7ae85e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36649b3b476ff3b770f8ad962ea8208fe3a396fbd20abb080f30898491784fe4`.

I checked evidence commit `b9ade71` against Go 1.27.0 `net/netip/netip.go`. A structural length error leaves a populated receiver intact. A successful long IPv6 payload uses the first sixteen bytes for the address and the tail for the raw zone. Native clears the original input before reading the zone back, which detects borrowed zone storage.

I ran `go run ./difftest/net/netip/binary-codec` on darwin/arm64 and reproduced 2,502 boundaries and 20,000 cases each for seeds 17, 2718, and 65537 against pinned native Go, the native oracle, and compiled Lean. Three independent literal rows also passed each declaration with `go run ./difftest/net/netip/binary-codec/review`. They distinguish staged append writes, size and exact wire bytes, little-endian tails, zone ownership, invalid prefix widths, and atomic decode failures. The scope covers reachable address states, nonnil decode receivers, valid append geometry, and disjoint source and destination. Exact growth capacity and resource-dependent allocation failures are outside scope. [Independent control](../../../../difftest/net/netip/binary-codec/review/main.go)

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source dispatches by length and installs addressed bytes and an owned zone only on success. The borrowed-zone mutation failed the control. The differential replay agreed on 2,502 fixed cases and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `0b84b16decc6a74aa52d79c217ad36579fde7db94e1a82b70548218930a91d5c`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
