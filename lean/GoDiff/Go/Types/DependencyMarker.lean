import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.DependencyMarker

open GoLean.Go.Types.DependencyMarker

def main : IO Unit := runTuple fun row => do
  let (marker, present) ← match row with
    | [marker, 0] => pure (marker, none)
    | [marker, 1] => pure (marker, some ())
    | _ => throw (IO.userError "invalid dependency marker profile")
  let result ← match marker with
    | 0 => pure (constIsDependency present)
    | 1 => pure (funcIsDependency present)
    | 2 => pure (varIsDependency present)
    | _ => throw (IO.userError "unknown dependency marker")
  return if result.isSome then "1" else "0"
