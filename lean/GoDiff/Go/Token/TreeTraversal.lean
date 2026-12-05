import GoDiff.Math.Bits.Tuple
import GoLean.Go.Token.TreeTraversal

open GoLean.Go.Token

private def fixture (mask : Nat) : RotationTree :=
  let slot (index id : Nat) := if mask / 2^index % 2 == 1 then id else 0
  ⟨4, #[{}, {parent := 2}, ⟨slot 0 1, slot 1 3, 4, 0, 0⟩, {parent := 2},
    ⟨2, 6, 0, 0, 0⟩, {parent := 6}, ⟨slot 2 5, slot 3 7, 4, 0, 0⟩, {parent := 6}]⟩

def main : IO Unit := runTuple fun row => do
  let [mask, current, located, parent, left, kind, stop] := row
    | throw (IO.userError "expected tree traversal profile")
  let tree := if kind == 1 then ⟨0, #[]⟩ else fixture mask.toNat
  let nodes := treeAll (if kind == 2 then none else some tree) stop
  return s!"{nodeNext tree current.toNat} {treeNextAfter tree located.toNat parent.toNat (left == 1)} [{String.intercalate "," (nodes.map toString)}]"
