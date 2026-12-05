# Independent review of `encoding/binary.Encode`

**Verdict: FAITHFUL**

## Current revalidation

The model checks encoded width before writing and preserves the suffix after the written prefix. Native controls exercise insufficient storage and unsupported inputs. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `85dff8112206fe7ba75ca3b6675a63df4b4494fffdaa534e102253178ee44e3c`

Checked the preflight and successful codec path. The equation specifies the encoded width and complete output state, including preservation on short or unsupported input and an untouched destination suffix on success.

Pinned Go 1.27.0 on darwin/arm64 agreed with the compiled model and oracle on 68,644 cases. Sampled cases used seeds 17, 2718, and 65537. The registered reviewer control passed.

## Previous HOLLOW review

The sole equation preserves storage on short recognized input. Zeroing successfully encoded bytes would satisfy it. The control requires a defined scalar to update exactly one byte without touching the suffix.

Pinned Go 1.27.0 darwin/arm64 comparison passed 68,644 profiles, with 20,000 each from seeds 17, 2718, and 65537. All 10 reviewer fixture rows passed. [Model](../../../../lean/GoLean/Encoding/Binary/PublicBuffer.lean) · [Comparison](../../../../difftest/encoding/binary/public-buffer/check.go) · [Reviewer control](../../../../difftest/encoding/binary/public-buffer/review/main.go)

Previous evidence digest `5a08ec42883423d43aa5baa5a7fc216e65acfbbb4d74e6201fd4debf328a8054`.

Previous evidence digest `a9a0ba800c0db21bcb8fe3d04efe076831747e8fd624a175daf6e481c74356ea`.
