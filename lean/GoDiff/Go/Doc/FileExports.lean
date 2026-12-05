import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.FileExports

open GoLean.Go.Doc

def main : IO Unit := runTuple fun row => do
  let nonnil :: length :: choices := row | throw (IO.userError "incomplete declaration row")
  let slots := (choices.zipIdx).map fun (_, idx) => idx + 1
  let filter : Nat → Option Bool := fun id =>
    match choices[id - 1]? with
    | some 1 | some 3 | some 4 => some true
    | some 5 => none
    | _ => some false
  let result := fileExports (if nonnil == 1 then some slots else none) length.toNat filter
  let payload := (result.backing.map fun ids => String.intercalate "," (ids.map toString)).getD "nil"
  return s!"{if result.panicked then "panic" else "ok"}:{result.length}:{payload}"
