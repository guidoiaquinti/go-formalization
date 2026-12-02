import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.MakeMapArshaler

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let [index, existing, merge, legacy, allow] := row | throw (IO.userError "expected map fixture")
  let input : MapArshalerInput := match index with
    | 0 => .null
    | 1 => .object []
    | 2 => .object [.entry 0 (some 1)]
    | 3 | 7 => .object [.entry 0 (some 1), .entry 0 (some 2)]
    | 4 => .object [.badKey, .entry 1 (some 2)]
    | 5 => .object [.entry 0 none, .entry 1 (some 2)]
    | _ => .object [.entry 0 none, .entry 0 (some 2)]
  let current : List (Int × Int) := if existing == 1 then [(0, 7), (9, 8)] else []
  let (result, status) := makeMapArshaler (merge == 1) (legacy == 1) (allow == 1) current input
  let payload := match result with
    | none => "nil"
    | some members =>
      let ordered := members.mergeSort (fun a b => a.1 ≤ b.1)
      "{" ++ String.intercalate "," (ordered.map fun (k, v) => s!"{k}:{v}") ++ "}"
  return payload ++ "|" ++ status
