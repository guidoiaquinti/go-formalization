import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.SubsterTerm

open GoLean.Go.Types.SubsterTerm

def main : IO Unit := runTuple fun row => do
  let [identity, tilde, source, replacement] := row |
    throw (IO.userError "expected term identity, tilde, source and replacement")
  let input := if identity < 0 then none else
    some ⟨identity.toNat, tilde == 1, if source < 0 then none else some source.toNat⟩
  return match substTerm input replacement.toNat with
  | .error .nilTerm => "nil pointer panic"
  | .error .nilType => "nil typ"
  | .ok term =>
    let storage := if term.identity == identity.toNat then "kept" else "new"
    s!"{storage}:{term.tilde}:{term.typeIdentity.getD 0}"
