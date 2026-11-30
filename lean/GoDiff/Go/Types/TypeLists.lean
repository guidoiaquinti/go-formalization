import GoLean.Go.Types.TypeLists
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Types

private def items (xs : List Nat) : String := String.intercalate "," (xs.map toString)
private def slice : Option (List Nat) → String
  | none => "nil"
  | some xs => "[" ++ items xs ++ "]"

def main : IO Unit := runTuple fun row => do
  let mode :: index :: stop :: rest := row | throw (IO.userError "expected mode, index, stop and identities")
  let xs := rest.map Int.toNat
  let l : TypeListView := if mode == 0 then none else if mode == 1 then some none else some (some xs)
  let indexResult := fun r : Option Nat => r.map toString |>.getD "panic"
  let fresh := match newTypeList ((typeListList l).getD []) with
    | none => "nil"
    | some _ => "shared"
  return s!"{slice (typeListList l)}|{typeListLen l}|{indexResult (typeListAt l index)}|{items (typeListTypes l stop.toNat)}|{slice (typeParamListList l)}|{typeParamListLen l}|{indexResult (typeParamListAt l index)}|{items (typeParamListTypeParams l stop.toNat)}|{fresh}"
