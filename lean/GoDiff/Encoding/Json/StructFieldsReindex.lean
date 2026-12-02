import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.StructFieldsReindex

open GoLean.Encoding.Json

private def path : Int → FieldPath
  | 0 => ⟨0, []⟩
  | 1 => ⟨7, []⟩
  | 2 => ⟨1, [0]⟩
  | 3 => ⟨4, [2, 9]⟩
  | _ => ⟨5, [3, 0, 6]⟩

private def render (p : Nat × Option (List Nat)) : String :=
  s!"{p.1}:" ++ (p.2.map (fun xs => String.intercalate "," (xs.map toString))).getD "nil"

def main : IO Unit := runTuple fun row => do
  let [a, b, fallback] := row | throw (IO.userError "expected three path codes")
  let (fields, extra) := structFieldsReindex [path a, path b]
    (if fallback < 0 then none else some (path fallback))
  return String.intercalate "|" (fields.map render ++ [extra.map render |>.getD "absent"])
