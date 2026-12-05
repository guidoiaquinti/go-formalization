import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.Clone

open GoLean.Go.Types.Clone

def main : IO Unit := runTuple fun row => do
  let tag :: values := row | throw (IO.userError "missing pointer representation")
  let input : Option (PointerView (List Int)) :=
    if tag == 0 then none else some ⟨if tag == 1 then some 0 else none, values⟩
  return match clone input with
  | none => "nil pointer panic"
  | some copy =>
    let relation := match copy.identity with
      | none => "zero-sized:"
      | some id => if id == 0 then "shared:" else "separate:"
    relation ++ String.intercalate "," (copy.value.map toString)
