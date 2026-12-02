import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.MakeStringArshaler

open GoLean.Encoding.Json

private def bytes (s : String) : List Nat := s.toUTF8.data.toList.map UInt8.toNat
private def asString (xs : List Nat) : String :=
  String.fromUTF8! ⟨(xs.map UInt8.ofNat).toArray⟩

def main : IO Unit := runTuple fun row => do
  let [tag, stringify, legacy, format, merge, initial, code] := row |
    throw (IO.userError "expected string arshaler fixture")
  let options : BoolArshalerOptions :=
    ⟨tag == 1, stringify == 1, legacy == 1, format == 1, merge == 1⟩
  let current := if initial == 0 then [] else bytes "a\"b"
  let input : StringArshalerInput := match code with
    | 0 => .null
    | 1 => .string (bytes "plain")
    | 2 => .string (bytes "\"a\\\"b\"")
    | 3 => .string (bytes "\"null\"")
    | _ => .other
  let (encoded, value, status) := makeStringArshaler options current input
  let output := match encoded with | .ok token => asString token | .error err => err
  return s!"{output}|{asString value}|{status}"
