import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.NewMethodSet

open GoLean.Go.Types.NewMethodSet

def main : IO Unit := runTuple fun row => do
  let [root, left, right, pointer, special] := row | throw (IO.userError "expected method-set profile")
  let embedded (index : Nat) (tag : Int) : List Candidate :=
    if tag = 0 then []
    else
      let indirect := pointer == 1 || tag == 2
      [⟨2, [index, 0], true, indirect, false⟩, ⟨1, [index, 1], false, indirect, false⟩]
  let direct := if root ≥ 2 then [⟨2, [0], root == 3, pointer == 1, false⟩] else []
  let fields := if root == 1 then [2] else []
  let levels : List Level := if special == 3 then [⟨[], [⟨2, [0], false, true, false⟩]⟩]
    else [⟨fields, direct⟩, ⟨[], embedded 0 left ++ embedded 1 right⟩]
  let result := newMethodSet (special == 1 || special == 2) [1, 2] levels
  if result.isEmpty then return "empty"
  return String.intercalate ";" (result.map fun m =>
    s!"{m.name}:{String.intercalate "," (m.path.map toString)}:{m.indirect}")
