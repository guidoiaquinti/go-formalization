# Independent review of `net/url.PathEscape`

**Verdict: FAITHFUL**

Evidence SHA-256: `622ed1eef549fca154e60d15281f7f4f280171210f283d12fd290063fd66e521`

The wrapper uses the path-segment mode. Its result retains raw plus and encodes space and slash. The executable directly compares the wrapper with the model.

The current replay passed 65,636 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 9 fixed reviewer fixtures passed against Go and Lean. Escaping a literal plus changed a fixed observation.

Previous fingerprint `5d10372318330561d4f7709f26d84a9f6dd312a490ac2e80cb6e1ac6cfd7d55c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e1225f3d3a5371bbcceccc891eeff451345540a05f428e524a94b4b5a413811`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `220adede1400a6b589dad1ff260ebbeac9c4630e32f5b4087288db933a64b08e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9dcae0e8cff116e567c598e1ba02896f0d0fb33b3ff57bf4deceb844f5f6a92a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df861fb78c1693254b32442a014dc9e4131aaada77731d9e2953ec2010827279`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `436815ba94705ef5b569c57724bb0d657218970fcd865ba493545c6cab36dbb8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af937c35c648d9c10d389c90715f2093cca95e41a707327c4b955a74f1fa1793`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed5b15e25ad6c939f1f9f829deb48854692347176d375f8eb359be7acfa230f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b0e76807c98919b3cc26d480cb151a0f8f0cf1316b7d69bbbc68d8acbfe8bde`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cf13ebcd2b603206d6c7920af67145519f4144341ccd6c9ef318d4c61ba4877`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f668c4504c546fb5dc1914965162605cf7d1ee2e3ad579aa2e9bf6401525ea42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a479a2d36a100dc9b6e061b7a3a6e13905637982abf29d31af8034d9cbf1b39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `129758323ace7dc882ddbf5e0fe0c8d19ce92f7197cd491a6778e233da685daa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ca2c9b91cb3a0a02e21eb9e6bec4f0b7cb361af3cd0176b0128a6197b67ea5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a120c708666f94723bc1bfe22bb7718a1cc1f87ec78bbfdc1e1a3c3da256c6a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4dfd16ec1eb58ac6f30c7802933e649212f4d5df0a8c82eb11a1751301f5f728`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b574dbae4cdb94e51036f261eb9f9323fcf13b19f8914d78f108884088fc3d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6817c90607b35ae6b5439f3a9208df50ebc7e5000f24fc8551f73e510bd6a0f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12350943f8e993839df51e42155b65357f6af3004daa5d3faf77c5565c8f7542`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24f1aa94bae75ab41e02865a38e32860f98a2542f72c870db472f3297e6fdbb1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7be5d48dedb8f6a1565c3cb901aaf7f17684f13ab67bf81891328e4e9b1d5049`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `263030936709136594dedc65c09a9ca3553d2a71f8066d3a566f01fc2441e9bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef2a4b4ddaaa278438364e1fa39a6b849b8c8d12cd8ab4c5ca6dafaa0d22399e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f32eafd998df994a4bebb350c5a318f20db716af2b86d39c08be2689116d21c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f90cb126164403a2176a4285f0768949bf25460d48dbb2ff3eb32a6bd772ba5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a2178981cc821b53435d8d5947e03db14b9045761d95d4f2b821121b65bafd2`.

I checked the pinned Go 1.27.0 declaration and lookup table against the Lean model and exact native comparison. The path segment wrapper preserves an input plus, escapes a slash and percent-encodes spaces. It accepts raw strings including malformed UTF-8.

I ran `go run ./difftest/net/url/escape/review` on darwin/arm64. Nine independent literal rows matched all six native declarations and compiled Lean. Four mutation witnesses distinguish overly broad hex classification, plus conversion for a combined mask, escaping the path-segment plus and lowercase hex output. The author comparison passed all 65,536 byte and mode combinations, 100 additional boundaries and 60,000 samples at seeds 17, 2718 and 65537. [Reviewer control](../../../../difftest/net/url/escape/review/main.go)

The claim concerns bytes and observable output. Allocation failure and output storage identity are outside scope.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
