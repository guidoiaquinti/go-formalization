import GoLean.Encoding.Json.DurationAppendMarshal

namespace GoLean.Encoding.Json

/-- Go 1.27.0 encoding/json/v2/arshal_time.go:266–276.
The parsers supply both results of the Go assignment, including the
duration returned alongside an error. -/
def unmarshalDuration (format : DurationFormat) (input : List Nat)
    (units iso : List Nat → Int × Bool) (decimal : Nat → List Nat → Int × Bool) :
    Int × Bool :=
  match format with
  | .units => units input
  | .iso8601 => iso input
  | .decimal width => decimal width input

theorem unmarshalDuration_decimalResult (width : Nat) (input : List Nat)
    (units iso : List Nat → Int × Bool) (decimal : Nat → List Nat → Int × Bool) :
    unmarshalDuration (.decimal width) input units iso decimal = decimal width input := rfl

theorem unmarshalDuration_isoFailure (input : List Nat) (units : List Nat → Int × Bool)
    (decimal : Nat → List Nat → Int × Bool) :
    unmarshalDuration .iso8601 input units (fun _ => (0, true)) decimal = (0, true) := rfl

end GoLean.Encoding.Json
