# Independent review of `archive/zip.timeToMsDosTime`

**Verdict: FAITHFUL**

The source reads local civil fields, including after a zone offset crosses a date boundary. It packs by truncating odd seconds and converting to uint16, so years beyond the 1980–2107 range wrap in the date word. The theorem checks the first odd second. Independent controls include both year wrap directions.

The author scope covers nonnil header receivers, Gregorian UTC decoding, and packing from projected civil fields. Location object internals and monotonic clock implementation details are outside the Lean model. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 3,150 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Six independent literal controls passed. Packing the local fields in SetModTime disagrees on all 6, and rounding odd seconds upward disagrees on 4.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/archive/zip/dos-time/review
```

Evidence SHA-256: `ae36259400a5dbb55859dc0eb6d5be0aa501ac197fcad416e936243beeab9358`

The packing check uses the supplied civil components, wraps the 16-bit words and truncates odd seconds before packing.

The current Go 1.27.0 darwin/arm64 and Lean replay passed 63,150 rows using seeds 17, 2718 and 65537. Six fixed controls passed with mutation disagreement counts [6, 4].

Previous fingerprint `bc2959c81f52030fb79b5a5b0dedf7171ca85c86231bf6ed33047fcd1a30a229`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c6fbb687f6fcab9e20ef7780b80512f179430bbccf98fbdf21fb4deeb5a5592`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad5334540045b8d78d11189276806870fa91639a6c6cd9a7557a0dedf8e65620`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2302829360e39bd94fb7622a0302823ef67d3e5bdd12ee6f006e2057b6c18d2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e92f3967c7fc94c1789d1784440b8aeb0dd4fa46d74fc76c3ccdee319d06a233`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `374d5fc46bc259b22d4ad3d92b16cb92812234ec7b92102d48eeb22a33d53dbd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85dd0fb2d0930be4cbface75a08254cfc9e713ff7d3d5031b2b94d5bc1a88b0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f8ca168b0ff73efb3df26493097379b77399eadf298b6bd6161c7ebe2424f3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56f652372bc6c2344fd69ce64c890086dad318542b9e21fdd57c644595afc197`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `baf5d99ef3c1fdc9767247eae751aefd88d1fc08511b7c69b4b730b0b73202f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f385d0f5dfe82b53eed753447ba77e907478eaaaac17565b5f3319331c7b0a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aad6c654f039fda546cbbdd7ae42eaa564cbe8b2769fb0db751ef76023ea8283`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb5b10ed28a202053aa866601aca8d94c635347b8ff2d8428205137698222456`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11bbd087e24048a02e0a7fc61bb263b400e5ca445e77ed6f76c8921f4b1bb9ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad6802da9458518fd478a20d90ee9ac3002dc84ef9e831ec9e4907544d745f0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90123c2d1985ce8ead369922a3047b291b3298b14f60e22fb09b3681c6af505c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f73d2ae5628b515375227fa223d7dc89d7da3c1564a34a056c7c7705bf0e7e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82b0e656f86a71850b150a795fc92152104d49ebbe1c36d26de3da0e8784d6d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d11a0617a0ef4884eda24671c9287512412f9106648a8f6f5981d02e345da7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f67476186c6d0968c00b88523cbd4472e7fa150c26b93ce6f2d99d43be846f46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1fcd51c1fd84df88f22461e4c5fbcb3b648249ef173ffbc5a73ffd6a0a962ad6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5fb0580e6d52cd70fcac30a54d9f84aba346a6c73bbe18812f048e19338ffb27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c8f9ee6a7cddbc9115d38231dcb2105bb801c365f0ad2dcec119d1d39fe4bb8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d4b5110a1adef5a2a38d13a4882402776977325f98d4fa19e749e2dd4537006`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4078acfc872753c51bf90105c5149e91c8421270111903982115f21bb5ae623`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d66a8c81e413d8f3c7defc56e5b9a0b96f54be902c9246569ffd9fe65973e50`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
