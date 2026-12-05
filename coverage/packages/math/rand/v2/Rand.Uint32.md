# Independent review of `math/rand/v2.Rand.Uint32`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/Word.lean) · [Comparison](../../../../../difftest/math/rand/v2/word/check.go)

Evidence SHA-256: `15790a45ca1a0d1635bffd1d277fbfb55b02ee470856499c9b8b1edfda0df23e`

## Independent review, 2026-11-28

Go takes the high 32 bits of one source word. Lean records the single pull and uses division by 2^32, with a direct theorem for the same interval. The overlay checks nil receiver/source and callback panic behavior with the returned value. Substituting the low 32 bits fails 64 of 69 controls.

The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The comparison checked 1,536 boundaries and 60,000 samples. Sampled cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `4a1cc42e7921382e132dab3bc4e39ebefe83e971a8c4de49dfcb53baf76334ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47c92b74caa7f50c237f66822feab6906f72c76a942123ef732046f6d2e1f57b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86e5b17b11fa9d74a4a6d8ed76edf6d2640ebb7498600b442eff9f37f1b3b72d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `080281ee7f8a07e443a0db127cbad6152b4a561182488193866596b48d476e8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce7ecfb5760e63ea7f2fe72cfc261bdbed360181f9b37dd0d6ada43853292473`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `519b845eef151273576d1ce963969a24424e46e67f4eadea4720a6af6e47aa0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `afabfb8335f145504e9d3523ad5d2329eb531c2feed8f79db4bb6c0a002fbdad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8afccd04b0651120aef4dcf5efe22b1c93c538a145510314728c21ab319e6e8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0cf274bf25c1c7c89bf2e68325fef5e830687e5d3ff51e6e74a80b826de1f24f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33ea4f59d18c563e4e7840dcf6dd8a7d62e25213207a653b16b133d718c14625`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64f3b992b7153743910d5614b44c24f839da92ef7bb7172d1e336a1ffd00425a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `368fde7957a88ab63fbe5d81dc402656097f90b1fbbb02703c312e74d2a634f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b5978b598615d214e583f1db0431a22884ec2d4048fc7644bd1f720951606fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23c82d6aa2a8671ec5722652002f075e09a4ce93aed1aea8c5336dcfbf317fd9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8dc5267d385c22b74727070748afe70026ba3dcc993f5bcee74dd284be6a2743`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ef5adc9bb1e99c0ab8af07ba8785c201f691cc165e9a2dadf66c0f45ae6b779`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5eee9110acc86fb5a88c3668fcc4f21195737600437a9ed4a51cbc1a35ce348`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `457c4aa5633579386192fcdb5789f609fc6aad46350eb40f9698580321dd3689`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d212987fca730b7990a3bd2d7b8fed3597ef1c3055575748430e83f562962453`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11afd8879790894a156da408b42878082018d2c81f47ff656444ed0636efeba4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bcfe9d14e742d49100918b46d430f315d4dbf9f59b5414c7087c7ad73de1cd0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec136b1c28599ee273f2c2df4dbac59731f8c1095ecf1bb44e95daaa877c7ba2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69faa8ce069a29a15821cc8197501601cfd27ba25fd530af5351ab7fe95b773b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66784bb4aa60c8082bc9560c137d8544845bf08ab47c3e340601824b1a4c99ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b92c2a7981a58563b6ff6b193523eea1b4c92ef454cbb7daa8bfe5ddc175789`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ee88aa09fdc4cd832d31b934973da93d01ada7c51fec90c6c5e5f167ada532f`.

One draw returns the upper 32 bits. Substituting the low 32 bits failed 64 basis cases. The native controls verified the identical source panic object after exactly one pull and nil dereference without a pull for nil source and receiver. All 61,536 author cases and 69 independent native and Lean cases passed. The author seeds were 17, 2718 and 65537. The reviewer control includes zero, all ones, and all 64 one-hot words. [Model](../../../../lean/GoLean/Math/RandV2/Word.lean) · [Comparison](../../../../difftest/math/rand/v2/word/check.go)

Native 32-bit execution and arbitrary callback effects are outside the review scope. [Reviewer control](../../../../difftest/math/rand/v2/word/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
