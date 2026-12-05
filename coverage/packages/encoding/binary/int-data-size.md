# Independent review of `encoding/binary.intDataSize`

**Verdict: FAITHFUL**

## Current revalidation

The table proof fixes fast-path widths and returns the original slice alias only for the predeclared byte slice. The native fixtures compare size and alias observations. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `3f4b86576713d58387ef2be64a0571ef54696aef266fd79245a1baa2bcfbd3ca`

The independent reviewer checked exact scalar categories, pointer matching, slice length scaling, and the byte slice alias. The equation determines every modeled result. The comparator and controls observe native typed-nil, defined type, and alias behavior within the native int-fit limit. The replay passed 61,440 profiles and eight independent control rows.

The pinned Go 1.27.0 darwin/arm64 comparison and control passed. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/IntDataSize.lean) · [Comparison](../../../../difftest/encoding/binary/int-data-size/check.go) · [Reviewer control](../../../../difftest/encoding/binary/int-data-size/review/main.go)

Previous evidence digest `3398b8d4a1421bcfcc7e3b3f9c5609b20dee41f465d19f4e87cf796887a9bd34`.

## Previous HOLLOW verdict

The alias, atom/pointer correspondence, and unsupported equations do not fix atom widths or slice multiplication. Setting uint32 width to eight would satisfy them. The fixtures compare scalar and slice widths and observe byte-slice identity.

Pinned Go 1.27.0 darwin/arm64 comparison passed 61,440 profiles, with 20,000 each from seeds 17, 2718, and 65537. All 8 reviewer fixture rows passed. [Model](../../../../lean/GoLean/Encoding/Binary/IntDataSize.lean) · [Comparison](../../../../difftest/encoding/binary/int-data-size/check.go) · [Reviewer control](../../../../difftest/encoding/binary/int-data-size/review/main.go)

Previous evidence digest `419610d23b02edb7dd70ebf3212fcb0fd9babc5484a877864e9ff623bfba08d3`.

Previous evidence digest `16ea8c0161218dc99e47922b35e8eedade156040806069c61c9901e4f765d782`.
