import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.PkgNameString

open GoLean.Go.Types.PkgNameString

private def decode : List Int → IO (Option Bytes × List Int)
  | size :: raw =>
    pure (if size < 0 then none else some ((raw.take size.toNat).map Int.toNat), raw.drop size.toNat)
  | _ => throw (IO.userError "incomplete package name")

def main : IO Unit := runTuple fun row => do
  let input ← match row with
    | [-1] => pure none
    | raw => do
      let (name, rest) ← decode raw
      let (path, rest) ← decode rest
      let (owner, rest) ← decode rest
      let (imported, tail) ← decode rest
      if !tail.isEmpty then throw (IO.userError "extra package fields")
      pure (some ⟨name.getD [], path, owner, imported.getD []⟩)
  return match pkgNameString input with
  | .error () => "panic"
  | .ok text => String.intercalate "," (text.map toString)
