import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.PackageImports

open GoLean.Go.Types.PackageImports

def main : IO Unit := runTuple fun row => do
  let input ← match row with
    | [-2] => pure none
    | [-1] => pure (some none)
    | capacity :: ids => pure (some (some ⟨capacity.toNat, ids.map Int.toNat⟩))
    | _ => throw (IO.userError "expected imports slice profile")
  return match packageImports input with
  | .error () => "panic"
  | .ok none => "nil"
  | .ok (some view) => String.intercalate "," ((view.capacity :: view.packages).map toString)
