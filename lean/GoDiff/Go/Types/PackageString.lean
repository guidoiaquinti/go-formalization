import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.PackageString

open GoLean.Go.Types.PackageString

def main : IO Unit := runTuple fun row => do
  let input ← match row with
    | [-1] => pure none
    | len :: raw =>
      if len < 0 || raw.length < len.toNat then
        throw (IO.userError "invalid package name length")
      else do
        let bytes ← raw.mapM (wordInput 8)
        pure (some ⟨(bytes.take len.toNat).map BitVec.toNat,
          (bytes.drop len.toNat).map BitVec.toNat⟩)
    | [] => throw (IO.userError "missing package input")
  return match packageString input with
  | .error () => "panic"
  | .ok text => String.intercalate "," (text.map toString)
