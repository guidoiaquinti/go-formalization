import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.MakeIntArshaler

open GoLean.Encoding.Json

private def bytes (s : String) : List Nat := s.toUTF8.data.toList.map UInt8.toNat

def main : IO Unit := runTuple fun row => do
  let [width, tag, numbers, legacy, merge, format, index] := row |
    throw (IO.userError "expected integer arshaler fixture")
  let bits := width.toNat
  let cutoff : Nat := 2 ^ (bits - 1)
  let forms := #[toString (cutoff - 1), toString cutoff, "-" ++ toString cutoff,
    "-" ++ toString (cutoff + 1), "1.5", "18446744073709551616"]
  let input : IntArshalerInput :=
    if index == 0 then .null
    else if index == 1 then .other
    else if index < 8 then .number (bytes forms[(index - 2).toNat]!)
    else if index < 14 then .string (bytes forms[(index - 8).toNat]!)
    else .string (bytes #["+7", "07", "null", "-0"][(index - 14).toNat]!)
  let (encoded, value, status) :=
    makeIntArshaler bits ⟨tag == 1 || numbers == 1, legacy == 1, merge == 1, format == 1⟩ (-7) input
  let output := match encoded with | .ok token => token | .error err => err
  return s!"{output}|{value}|{status}"
