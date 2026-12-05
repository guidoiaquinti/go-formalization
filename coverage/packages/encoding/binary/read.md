# Independent review of `encoding/binary.Read`

**Verdict: FAITHFUL**

## Current revalidation

The reader model follows finite ReadFull requests and preserves destination state until a complete prefix is available. Native controls check partial EOF, wrapped error identity and exact request sizes. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `5d2da389be9b56d8f2bc7209416c46c46981baf18137f4d67f54937b241c0609`

The independent reviewer checked that the request schedule distinguishes filling the request from exhausting the source. The layout equation exposes the request sizes and unchanged destination on errors. The comparison checks error identity while the model uses error classes. Unsupported values use the unsupported form.

Pinned Go 1.27.0 on darwin/arm64 agreed with the compiled model and oracle on 68,644 cases. Sampled cases used seeds 17, 2718, and 65537. The registered reviewer control passed.

## Previous HOLLOW review

The sole equation fixes empty read requests for unsupported input. Returning zero for successful reads or mapping wrapped EOF to unexpected EOF would satisfy it. The control checks precise request sizes and distinguishes EOF from wrapped EOF and unrelated errors.

Pinned Go 1.27.0 darwin/arm64 comparison passed 68,644 profiles, with 20,000 each from seeds 17, 2718, and 65537. All 9 reviewer fixture rows passed. [Model](../../../../lean/GoLean/Encoding/Binary/PublicStream.lean) · [Comparison](../../../../difftest/encoding/binary/public-stream/check.go) · [Reviewer control](../../../../difftest/encoding/binary/public-stream/review/main.go)

Previous evidence digest `e87100488a08892cd0535b553f9abffe34837489e639b8c43161e0ab2558a0fe`.

Previous evidence digest `09c35f100435da71db115a91df86a11eb9a6561a2d7956f2a756ae96e05b5960`.
