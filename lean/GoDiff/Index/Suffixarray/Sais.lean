import GoLean.Index.Suffixarray.Sais
import GoDiff.Math.Bits.Tuple

open GoLean.Index.Suffixarray

private def wire (result : SaisResult width) : String :=
  s!"{result.scratchHead}:{String.intercalate "," (result.order.map (toString ∘ BitVec.toNat))}"

def main : IO Unit := runTuple fun row => do
  let offset :: head :: raw := row | throw (IO.userError "expected suffix construction fixture")
  let text := raw.map (BitVec.ofInt 8)
  let ints := raw.map (fun b => (b+offset).toNat)
  return String.intercalate "|" [wire (saisByte32 text head),wire (saisByte64 text head),
    wire (sais32 ints head),wire (sais64 ints head)]
