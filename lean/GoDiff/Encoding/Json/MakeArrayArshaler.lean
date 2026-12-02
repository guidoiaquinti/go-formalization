import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.MakeArrayArshaler

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let [index, merge, length, legacy] := row | throw (IO.userError "expected fixed array fixture")
  let value : Int → Int → Int × Option String := fun n _ => (n, none)
  let wrong := fun (old : Int) => (old, some "element")
  let null : Int → Int × Option String := fun old => (if merge == 1 then old else 0, none)
  let input : FixedArrayInput Int := match index with
    | 0 => .null
    | 1 => .other
    | 2 => .array []
    | 3 => .array [value 1]
    | 4 => .array [value 1, value 2]
    | 5 => .array [value 1, value 2, value 3]
    | 6 => .array [wrong, value 2]
    | 7 => .array [value 1, wrong, value 3]
    | _ => .array [null, value 2]
  let (result, err) := makeArrayArshaler 0 (merge == 1) (length == 1) (legacy == 1) [7, 8] input
  return String.intercalate "," (result.map toString) ++ "|" ++ err.getD "ok"
