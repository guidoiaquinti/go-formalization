import GoDiff.Math.Bits.Tuple
import GoLean.Fmt.PPState

open GoLean.Fmt

def main : IO Unit := runTuple fun row => do
  let [w,p,wp,pp,mask,flag] := row | throw (IO.userError "expected fmt state")
  let s : PPState := ⟨w,p,wp == 1,pp == 1,mask.toNat⟩
  let (width,hasWidth) := ppWidth s
  let (precision,hasPrecision) := ppPrecision s
  return s!"{width}|{hasWidth}|{precision}|{hasPrecision}|{ppFlag s flag}"
