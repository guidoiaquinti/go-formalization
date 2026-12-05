import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Trace.Raw.EncodedSize

open GoLean.Internal.Trace.Raw

def main : IO Unit := runTuple fun row => do
  let hasData :: size :: args := row | throw (IO.userError "expected flag, payload length, and arguments")
  let args ← args.mapM (wordInput 64)
  return toString (eventEncodedSize (hasData != 0) (args.map BitVec.toNat) size.toNat)
