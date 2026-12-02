import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.MakeBytesArshaler

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let [index, fixed, merge, length, loose] := row | throw (IO.userError "expected byte arshaler fixture")
  let input : ByteArshalerInput := match index with
    | 0 => .null
    | 1 => .other
    | 2 => .string 0 [] false true
    | 3 => .string 4 [1] false true
    | 4 => .string 4 [1, 2] false true
    | 5 => .string 4 [1, 2, 3] false false
    | 6 => .string 5 [1] false true
    | _ => .string 1 [] true true
  let (values, status) := makeBytesArshaler (fixed == 1) (merge == 1) (length == 1) (loose == 1) [7, 8] input
  let payload := match values with
    | none => "nil"
    | some values => "[" ++ String.intercalate "," (values.map toString) ++ "]"
  return payload ++ "|" ++ status
