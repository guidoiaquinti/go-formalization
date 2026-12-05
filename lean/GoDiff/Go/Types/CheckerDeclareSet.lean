import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.CheckerDeclareSet

open GoLean.Go.Types.CheckerDeclareSet

private def decode : List Int → Option (List (Nat × Object))
  | [] => some []
  | spelling :: packagePath :: objectId :: sourcePosition :: callSite :: rest => do
    let tail ← decode rest
    let package := if packagePath < 0 then none else some packagePath.toNat
    let source := if sourcePosition < 0 then none else some sourcePosition.toNat
    return (callSite.toNat, ⟨⟨spelling.toNat, package⟩, objectId.toNat, source⟩) :: tail
  | _ => none

private def snapshot (state : ObjectSet) : String :=
  let ids := (state.objects.map Object.identity).mergeSort
  s!"{state.initialized}:{String.intercalate "," (ids.map toString)}"

private def steps (state : ObjectSet) : List (Nat × Object) → List String
  | [] => [snapshot state]
  | (pos, incoming) :: rest =>
    let r := checkerDeclareInSet state pos incoming
    let ds := String.intercalate "," <| r.diagnostics.map fun d =>
      match d with
      | .redeclared atPos => s!"M@{atPos}"
      | .otherDeclaration atPos => s!"F@{atPos}"
    s!"{r.accepted}:{snapshot r.state}:{ds}" :: steps r.state rest

def main : IO Unit := runTuple fun row => do
  let initialized :: rest := row | throw (IO.userError "incomplete declaration set profile")
  let some inputs := decode rest | throw (IO.userError "invalid declaration set inputs")
  return String.intercalate ";" (steps ⟨initialized == 1, []⟩ inputs)
