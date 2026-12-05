# Independent review of `bytes.Buffer.WriteTo`

**Verdict: FAITHFUL**

## Pinned replay

The full `bytes` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Bytes/BufferWriteTo.lean) · [Comparison](../../../difftest/bytes/buffer-write-to/check.go)

Evidence SHA-256: `7297b44fae76f26ba3429ad4ced48c72c0e773c2214d7de1cb666c5d99203ccb`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `9cf3c9833c4b8b61bcd9cb130edf303882b8a8c22332b4809e93d498a01fac52`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8fdb8f7a1503a896e9d805104dfc01d55514025464731d78173ab0231e426524`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b6fc52c2f6cfc688cbddc602513b8ac09266f13c91cce697767ca553767ce43d`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ddf59b614e0e82875eac00e8a3cae32708593f3117cfea57bdb8ce15ae8a533f`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e09f79cdd4e4ace64241ee5b8cba3c4915b4976b6f1410b2f487f20207e76e7c`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c1847aeadefbb53744090c7cd8be8b12e0a9b6e095cd54dc291cbe302bc45294`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `8a3838d4f1c6c9f159906c8b06cac1e0b720049ffb8abe5dab9feb5cc5f6bd62`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `dc80470201d5a2980b332ca02d14b16a56aac950f2fddb8cef2fa98e28b0e40b`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `191de236579e9d4e74e2147185160513c6d559199e7fb387a879d4d8ce5885d2`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `8053e5bcee495e70cb5e04622f3bf57ce31eda28fdc16ba86447dad270aee1fb`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `82bae9492c92416bbf58b73550e968e33fbab1c20ff2fd60d2a6640a76a1a41a`.

I compared the evaluated model and check to the current scoped files and independently replayed 28,053 boundary rows and 60,000 samples at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. The registered reviewer control passed with the observations recorded below. Previous digest `88c13f49b5b0d59cd3208b9d6513717baca24e007e68f498424ff96a3b698a4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7540002d1349bfa0000a93851b1657c009ae58e8f923237ae93d655e9fefe836`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0dc6ada04f700751fa4a903b6a224ebb1c24de627120068e137054e69da1bce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6572147923bd39247b1503e97c57b7e19bc4f047a5572748319f6c4417bd3622`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88142ff08bfc44e42732f869148dc4bcd540f95a6cdc9592f59ac7e72478a613`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce0bd2af2e4f7b43cdd52078c07594a77fdf584b864d93b3b90b6133223bc211`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95fe578a1ca706eadcfe84fd82e1c1f190c6999f663a21362442e93391a02b04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0be5ee40ec7aff32da3f02d891b7cd4b8241dff2092f1eff640b7f0118174e34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdcc7e260121cd2bf08ef90360395bffa6d8ad6ee3a4d84ded0022da04b58f93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61e76bba7a6e95f46914567d2a71c2a41a582a66a8238fe38a378e8942cb6167`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0cf00130aaf04c20f986a65d28b7461d27ca1a90cdb37b329fe24ab98896cbf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3a0460298e7125b6d797968c0bcc394c8a2a4d79c0c2c87bc4a23dea8d7145e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a1287cc20f7a13546798248fd46244df01a15188e7ff24a8007eb88d69dc9b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80af812ef70651b27dc8caa568aef5e48f75d683943941d95787a0530fd0ce1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01c2836954db39808a36937f13ffd3e092995f5d1756078701d1bbaaf4337f5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22c11f3238698c3eaa627cabc98121b6bb02b68079ab6c6d7d37313173d1aa0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25f3c13978c05a79cb2a52dbcd2d0b5f349703b1b964d85ea85c85694d010e06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eda8ca21b1aa5d28e7602316b9502a1037bb7516b91e91eb3bb37ca345fb4a63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c703dcf0e3dd441d18310c38761888105c7bea3bfcec4f5676dce117e9dfc3e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44323be50a50578ba79131828db473c24e28e93ea8e3492ccd0175949ecc8214`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e352672e455cdea03788cec35b55999579828f8775b42405db3b7789b539acb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc1444fa07e8a5542db8060273d3be0c3a58c5813c8d5d42f375559ed47d3d87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55cfb1a2ea2901fc2401c134e0a159997087f75a92e0f006d43f924382d87f0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2fe2bdf1a0f66ec5167fd3738039200f0c27e72a21d8f80f2f4424680a40ee3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `786fe88975931bd308c5a766be9b4181e32c451ae711000f1c0ce0e140e3f7b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03473c44d94334bd17d19c6cdab54ee210997820440b5f5182ace4bb93f458c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07499debb1ae61637cedd0b51c127503ef04bbe6d6c95b573ab82792dc2f9275`.

Go 1.27.0 clears the last-read flag before calling the writer. An empty view bypasses the writer and resets. A nonempty view makes one call with the unread slice and its original remaining capacity. An excessive count panics before cursor advancement, even when the writer also supplied an error. Otherwise the routine advances by the reported count, returns a supplied error by identity before checking for a short write, and resets only on success. [Model](../../../lean/GoLean/Bytes/BufferWriteTo.lean)

Pinned Go and Lean matched all 28,053 boundaries and 60,000 samples at seeds 17, 2718 and 65537. Nine independent Go and Lean fixtures and three public callback sequences passed. The public control checked the offered capacity, invalidated read flag before the write, writer error identity on a full write, and the exact io.ErrShortWrite sentinel and remaining bytes after partial acceptance. Negative reports, writer panics and mutation of the offered bytes remain outside the declared scope. [Comparison](../../../difftest/bytes/buffer-write-to/check.go) · [Reviewer control](../../../difftest/bytes/buffer-write-to/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
