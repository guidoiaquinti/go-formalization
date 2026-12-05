import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.NilString

open GoLean.Go.Types.NilString

def main : IO Unit := runTuple fun row => do
  let obj ← match row with
    | [0] => pure none
    | 1 :: typePresent :: inScope :: name =>
      pure (some ⟨String.ofList (name.map fun point => Char.ofNat point.toNat),
        typePresent == 1, inScope == 1⟩)
    | _ => throw (IO.userError "incomplete nil object profile")
  return match nilString obj with
  | .error () => "panic"
  | .ok text => text
