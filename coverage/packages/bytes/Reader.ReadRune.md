# Independent review of `bytes.Reader.ReadRune`

**Verdict: FAITHFUL**

## Pinned replay

The full `bytes` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Bytes/ReaderRune.lean) · [Comparison](../../../difftest/bytes/reader-rune/check.go)

Evidence SHA-256: `1a90dee7decce197b6f4c7b6348441d44205da0e8dfbb779b875b2a6d465a3ae`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `293d10509ce8e4bccc7ded643a1f94f092bcd41ea1fc5e1bd9782daf206be073`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `fa8610a6519295ec06cd965f02901aec0f9b83fdd9b8cecb493deb4c12091fe4`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `df8b93fe2085b81479b2771dd98d32ecfc627afcdb836f4ee5fed7a398e8f9ce`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c92a3494930fa7dca4c033fa680fe86b57b31984482ae041f75f9cc6650406d5`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `47b06f8a3ebbf8aebd0267f3c3dc4bcda4843763bd6a4e52dec3fa1c5fd2bbe6`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0fba995a03d092e7f8a336c1e1806a677a02aaedc068da7767b2c62f29a6542f`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `ac2a9b1b713ec8cb244619ef7cc340f79a9d16f2e04ed13f94e4aacdbfe75a13`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `63a62ad7682642846ec9d09ea21cd0895fc7bdeb78da00a11158929233dac928`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `79522f32766e10e43df3621ddc96593618ca1d4f37f37fe9cc2e89e9aad2d417`.

I independently replayed 4,099 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. The source, model and registered control matched the integrated evidence. Pinned Go 1.27.0 darwin/arm64 and Lean agreed, and the reviewer control passed. Previous digest `4b59911fe5df7d3991daa286abc0df89d39a0e3108cdedb95c6c8e5d1f8b8773`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58afcfb2aa758819f04a7efbd9dd27df1d31541aabde1967db4bd4da39f22503`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8a7ae6568703873a9d398ecf16780d1dac8f84f458ea839524256fb2e201374`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eacb55a3874f9d58ce6b4805cde66937c620443e84621c4a59ec78f702bf3156`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74fdbb2fe21d2f3c7522fa8495815e8153cb46ece55dca8b6227cb5cd5b50981`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f0f07c9a5272929fe2947782d99f1a2b7e3a4d7fb7e954ecb0457012efdffa8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5492034a124a66da14ab62df376a288aaa8e556ce23cc2cb93f587d221afcc5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `704d66270bf5329afd7b89e656631e5f52c6115afb779acfc6315d6586db5b30`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c52637ff669f884acdc46f35c10e54a1fe00fa80424743934b20e4da24ccc264`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a2730f82838f38bbbffda0809979d55ded6a1de1141ade5c09770c1bc7fa38d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c0d093b0dfb6204e60d3a2e56aa4a92101417131e2a517ba78c2f664409e68c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ccc9cf20741d4f0f6463b81aa087798c514a5d729fece473a773b4cbc780eccd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96db8890bb38e6213275a0db7b4fb9df8e31eb9f1fcae469f919a77ae592e40f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04736c00e41280ccdbae27441d4fff1362626e89407f61fcf8c48605e575607e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da7a17571c910f3644bb3aa6d49df6fc7cc7395e72af459d680cbbe9e65dd3af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03c45e11fec69e4706a700e7121b24f41e66c83fb0235994b54128612cc3fdc8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9b53049fc446efdf6a843581ff8def266c77739a23e9cc095bb8b9fe8e08844`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5e6ccaed7a75319f5d70594894abe25c2b2e26c5347dcf351928e5988351907`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7a84672cecb9373bd3719ef5de41958a093ec93cc51f5ab93aa417b67964ae8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c39dd885af489b33966abf29b83b8c2c20bb6874dfb7f6881280b91e9fe7b71b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f06f816f1c2e1a581ae648d240b1bce06f82fe9062be314c4565a4935cf6dd56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `baa046cb75ae68832dca3cc3c6c3aeda2efa9a6383dc8a466c5b212a0abe8c99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0262d75d4840ef388411ac756624ead6aeb51510554a378f056f78577eccacb7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `053a37713d403181d2227f081bb0cb308584d9e235f76b66a5c85546458cf66f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af73b795bde0d2f7b079ccd2448de9a739773a1f7ce04f9274466e56f745dc0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `102ec5774a070cea5815dca40f567a12eff3729921b9b77fb590519226c57e8e`.

Go 1.27.0 clears the saved marker at exhaustion and returns zero rune, zero width and the exact EOF sentinel. The live path saves the input cursor, decodes ASCII in one byte or uses UTF-8 decoding, and advances by the returned width. Both paths preserve the original backing slice. Nil receiver dereference and error identity were checked in the native overlay. All 64,099 author inputs matched, including 60,000 samples at seeds 17, 2718 and 65537. [Model](../../../lean/GoLean/Bytes/ReaderRune.lean) · [Comparison](../../../difftest/bytes/reader-rune/check.go)

Nine independent paired native and Lean rows passed. Treating every replacement rune as width one failed one row. Retaining the old marker at EOF failed three. A public sequence distinguished a literal replacement rune from malformed input, rewound the literal rune, and checked that EOF invalidated the marker. Synthetic negative cursors and concurrent changes to the backing slice are outside scope. [Reviewer control](../../../difftest/bytes/reader-rune/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
