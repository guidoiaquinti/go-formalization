import GoLean.Compress.Flate.TokenEstimate
import GoDiff.Math.Bits.Tuple

open GoLean.Compress.Flate.TokenEstimate

def main : IO Unit := runTuple fun row => do
  match row with
  | [0, fuse, word] =>
    let bits ← wordInput 32 word
    return toString (mFastLog2 (fuse != 0) bits.toNat.toUInt32).toBits
  | 1 :: fuse :: count :: filled :: words =>
    let cells ← words.mapM (wordInput 16)
    let tokens ← wordInput 16 count
    return toString (estimatedBits (fuse != 0) tokens filled (cells.take 256)
      ((cells.drop 256).take 32) (cells.drop 288))
  | _ => throw (IO.userError "expected estimate fixture")
