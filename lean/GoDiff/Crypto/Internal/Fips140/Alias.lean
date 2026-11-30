import GoLean.Crypto.Internal.Fips140.Alias
import GoDiff.Math.Bits.Tuple

open GoLean.Crypto.Internal.Fips140.Alias

def main : IO Unit := runTuple fun row => do
  let [shared, xStart, xLen, yStart, yLen] := row
    | throw (IO.userError "expected storage relation and slice bounds")
  let x : Slice := ⟨xStart.toNat, xLen.toNat⟩
  let y : Slice := ⟨yStart.toNat + (if shared == 1 then 0 else 1024), yLen.toNat⟩
  return s!"{anyOverlap x y} {inexactOverlap x y}"
