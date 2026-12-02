import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.MakeFloatArshaler

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let [width, format, quote, legacy, merge, initial, input] := row |
    throw (IO.userError "expected float arshaler fixture")
  let formatting := match format with
    | 1 => FloatArshalerFormat.nonfinite
    | 2 => FloatArshalerFormat.invalid
    | _ => FloatArshalerFormat.default
  let current : FloatArshalerValue := match initial with
    | 1 => .finite "-0"
    | 2 => .nan
    | 3 => .positiveInfinity
    | 4 => .negativeInfinity
    | _ => .finite "1.25"
  let large : FloatArshalerValue := if width == 32 then .positiveInfinity else .finite "1e+100"
  let token : FloatArshalerInput := match input with
    | 0 => .null
    | 1 => .string "null" false none
    | 2 => .number (.finite "1.25") false
    | 3 => .string "1.25" true (some (.finite "1.25", false))
    | 4 => .number large (width == 32)
    | 5 => .string "1e100" true (some (large, width == 32))
    | 6 => .string "NaN" false (some (.nan, false))
    | 7 => .string "Infinity" false (some (.positiveInfinity, false))
    | 8 => .string "-Infinity" false (some (.negativeInfinity, false))
    | 9 => .string "+1.25" false (some (.finite "1.25", false))
    | _ => .other
  let (encoded, value, status) :=
    makeFloatArshaler formatting (quote == 1) (legacy == 1) (merge == 1) current token
  let output := match encoded with | .ok text => text | .error err => err
  return s!"{output}|{value.display}|{status}"
