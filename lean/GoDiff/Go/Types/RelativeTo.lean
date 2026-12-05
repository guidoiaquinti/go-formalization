import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.RelativeTo

open GoLean.Go.Types.RelativeTo

def main : IO Unit := runTuple fun row => do
  let reference :: candidate :: bytes := row
    | throw (IO.userError "incomplete RelativeTo profile")
  let host := if reference == 0 then none else some reference.toNat
  let other : Option PackageView :=
    if candidate == 0 then none else some ⟨candidate.toNat, bytes.map Int.toNat⟩
  let output : Option Outcome := (relativeTo host).map fun qualify => qualify other
  return match output with
  | none => "no qualifier"
  | some .nilPackagePanic => "nil package panic"
  | some (.text path) => "path:" ++ String.intercalate "," (path.map toString)
