import GoDiff.Math.Bits.Tuple
import GoLean.Go.Token.FileSetUpdates

open GoLean.Go.Token

def main : IO Unit := runTuple fun row => do
  let [maxInt, minimum, requested, size, remove] := row
    | throw (IO.userError "expected file-set operation fixture")
  let state : FileSetView := if minimum == 1 then newFileSet else ⟨minimum, [1], some 1⟩
  let (outcome, next) := match fileSetAddFile state maxInt requested size 2 with
    | .error msg => (msg, state)
    | .ok (base, installed) => (s!"ok {base}", installed)
  let after := fileSetRemoveFile next remove.toNat
  let ids (value : FileSetView) :=
    "[" ++ String.intercalate "," (value.files.map toString) ++ "]"
  return s!"{outcome} {next.base} {ids next} | {after.base} {ids after}"
