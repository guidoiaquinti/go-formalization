# Independent review of `go/types.Label.String`

**Verdict: FAITHFUL**

The pinned Go 1.27.0 source prints the label prefix and name, qualifying only an exact package-scope occupant with a nonempty path. It clears the type before suffix formatting. The model's formatting theorem characterizes the complete result independently of the shared qualifier, and its other equations cover stored type independence and nil receiver. Exact panic payloads remain outside scope. [Model](../../../../lean/GoLean/Go/Types/LabelString.lean) · [Comparison](../../../../difftest/go/types/label-string/check.go)

All 196 pinned Go and interpreted Lean cases and six independent controls passed. Ignoring the scope occupant, allowing an empty package path to generate a dot, and including the stored type each failed a registered Label proof. With proofs omitted for negative control, those mutations failed reviewer rows 3, 2 and 6, respectively. [Reviewer control](../../../../difftest/go/types/label-string/review/main.go)

Evidence SHA-256: `40b7135422869e5d3e2f8ad04a7741d3e20c22a239c15214779a5fa44008e670`
