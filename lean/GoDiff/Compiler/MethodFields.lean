import GoLean.Compiler.MethodFields
import GoDiff.Math.Bits.Tuple

open GoLean.Compiler.MethodFields

private def readView (id : Nat) (row : List Int) : IO (View × List Int) := do
  let cap :: len :: tail := row
    | throw (IO.userError "expected capacity and length")
  return (⟨id, cap.toNat, (tail.take len.toNat).map Int.toNat⟩, tail.drop len.toNat)

private def wire : Option View → String
  | none => "nil"
  | some v =>
    let items := String.intercalate "," (v.items.map toString)
    s!"{v.storage}:{v.capacity}:{items}"

private def initialized (v : View) : Fields :=
  match v.items with
  | [] => none
  | _ :: _ => some v

def main : IO Unit := runTuple fun row => do
  let (a, rest) ← readView 1 row
  let (b, rest) ← readView 2 rest
  let (c, _) ← readView 3 rest
  let m : MethodLists := ⟨initialized a, initialized b⟩
  let updatedDirect := setMethods m c
  let updatedAll := setAllMethods m c
  return String.intercalate "/" [
    wire (fieldsSlice m.direct), wire (fieldsSet c), wire (methods m), wire (allMethods m),
    wire updatedDirect.direct, wire updatedDirect.all, wire updatedAll.direct, wire updatedAll.all]
