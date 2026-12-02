import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.MakeSliceArshaler

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let [index, state, merge, legacy] := row | throw (IO.userError "expected slice fixture")
  let value : Int → Int → Int × Option String := fun n _ => (n, none)
  let null : Int → Int × Option String := fun old => (if merge == 1 then old else 0, none)
  let wrong : Int → Int × Option String := fun old => (old, some "element")
  let input : SliceArshalerInput Int := match index with
    | 0 => .null
    | 1 => .other
    | 2 => .array []
    | 3 => .array [null, value 2]
    | 4 => .array [value 1, wrong, value 3]
    | 5 => .array [value 1, value 2, null]
    | _ => .array [wrong]
  let current : Option (List Int) := if state == 0 then none
    else if state == 1 then some [] else some [7]
  let backing : List Int := if state == 0 then [] else [7, 8]
  let (result, err) := makeSliceArshaler 0 (merge == 1) (legacy == 1) current backing input
  let payload := match result with
    | none => "nil"
    | some values => "[" ++ String.intercalate "," (values.map toString) ++ "]"
  return payload ++ "|" ++ err.getD "ok"
