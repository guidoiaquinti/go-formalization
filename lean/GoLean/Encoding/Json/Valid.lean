import GoLean.Encoding.Json.ValueValidity

namespace GoLean.Encoding.Json

/-- Go 1.27.0 encoding/json/v2_scanner.go:23–43. Read and end-of-input
outcomes are supplied under the legacy decoder options. -/
def valid (first eofCheck : ReadOutcome) : Bool :=
  valueIsValid first eofCheck

theorem valid_exactlyOne (first trailing : ReadOutcome) :
    valid first trailing = true ↔ first = .ok ∧ trailing = .eof :=
  valueIsValid_exactlyOne first trailing

end GoLean.Encoding.Json
