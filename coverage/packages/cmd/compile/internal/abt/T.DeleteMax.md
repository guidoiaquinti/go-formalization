# Independent review of `cmd/compile/internal/abt.T.DeleteMax`

**Verdict: FAITHFUL**

Pinned DeleteMax returns the sentinel and nil for empty trees. Its populated branch removes the greatest entry and updates size. The fixtures reject selecting the minimum on two rows.

Pinned Go 1.27.0 and compiled Lean 4.35.0 matched the map oracle on 2,880 fixed and 60,000 generated rows at seeds 17, 2718 and 65537 on darwin/arm64. Three independent literal fixtures check empty trees, present and missing keys, replacement by a nil payload, reordered insertion, and repeated exhaustion. The model covers valid initialized trees through their normalized entries and opaque payload identities. Private AVL geometry and concurrent use are outside scope. The scoped kernel axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/abt/state/review
```

Evidence SHA-256: `8e2d079d194de3553001a5b97adac424c31cc928f57e906cadb1f10d1e61c316`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2417c45b82267bba73f33b01a03d41d0a0942b4ad5edfbfc5d02a95e1ad71e70`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5d3bee350c6ddce29a090b440c9099757e2ce8657cbfe452826b395de3b74194`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4ab73f669104bd8f2eee9cdda204c962eca85a716cf257e1d1971e119d3f3de0`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f5290479c454814199a94c66966210bc2be74a9806bc13a37edd3749f3c10682`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `fe149015ef9046cc06c62d49df86d7f5d40a45a38f7b3646a7d2eb85bae50cee`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `02381cfa241fbf7fe84748da7431f3383ad8a7a7f97729c04c792960623b13c4`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `cc5b3636885aca094f2664de130880e051d8a024156e4a77381ba5c50d3515c8`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `16827878600b5e03b97ebd9ae9d837670290266caefbb07fb4885e39e2017bc6`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `49d157020a568d5ffbf876e006cdd81ed5a104a824fa7e1792ef48be941d847f`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `842b1306df0c4d37bbc6427f2f849e4366d0055c958f2884fee6e32dd3e02afb`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `5979904460e0c965c3c9eb9ee715de61b9fcc40b77fe2e4bf3d27197974cd4f2`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `7113c6708a47b64ae3f5dc8366b332f46d01623af48afd0c984e4361684135dc`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `e9703139c38457dbe96204b9e79d6f74009c5c51d99896a41c16c772cdd51845`.

The empty tree returns the sentinel and nil. For a nonempty tree Go removes the maximum and returns its exact payload, which is the last ordered entry in Lean.

Pinned Go 1.27.0 and Lean agreed with the independent oracle on 2,880 fixed inputs and 60,000 sampled inputs using seeds 17, 2718 and 65537 on darwin/arm64. The shared control passed 3 fixed cases and rejected each of 8 mutants.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c12586a8ef15067a906e1b600bd02b4a659dfa0e96477765d97ed9503473e97d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf7eadd1a596f598f4e2d0591b19bb757f3804aa406a01ed57cc421be3efea8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e23eb2068e0f5cf2f3149466777c0e118627920dc53c5badb4986bd08308883f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b230bb2406b086fc42f3aeb00acef145a01bb6875785a7f202d20c20bd52d0ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72f99c64fe39507f99a73027d4ba4c785f3ae357e226c74fc84ca395bb50dd4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e93c5d119ac46f0fbd37110a66cd52b713645b42eadc755ef12c02b611fa4632`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `205f706f49f3714da425a5f083f386b53db0ede7f9359e008dc73f0bc4fd0e0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47a34c427429b0671ccabecd32f66733fa6aeaac954f05edb4b5f696e501a905`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87dfccd3d9bd8b00b5263b89e19f54b1981018c4c0908a57f7a593146b4f7097`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c340d583824a0587073dcc80b337bb461993c321b34dcb2130d97a470752f16f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d8d5095e2616eb46845956d85d3ae1d9cc440552c43ccbfc556b44b3db4735b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6db6b7dc99d46bd700bb44e4ed2f77973d3bf233d3dea18d56e00796c7d60b04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17bd34a8fd294ee9705284486187a10811bc855e896beef363417bd5e5b4c885`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22d8e00c6466b595ba59f09b13da3d93f9314c795cd4a14b8165f8516ffce1fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ecf7c3cd59665ba0c9e98e79a85ea775f6fbeccca014c2a3f17885a81bfcbbac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d00849377d9ccb1c5ec55fb4de2a4141f1f27f8ccb892b7c97daf0ec821a8bc6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9466b3a0d0944577d2526a327fc542d27ea8ebc1bdc08f67692511cd49d3de8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ea593d9d66c292d068efd08414d81f32faade172a8be7f94a7e9928564ac904`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d88c9f4fe29134e2a1b85b68ded03e8f8f9de9fccdc98ee07eefa1a3a240eb92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3ef6e82efaf0dc80dd42f9afd1cf431f2a3f902c5861079dfedb848218b04ac`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
