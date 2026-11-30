import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Sha3.ShakeMetadata

open GoLean.Crypto.Sha3

def main (args : List String) : IO Unit := runTuple fun row => do
  let [size, rate] := row | throw (IO.userError "expected digest size and rate")
  let state : Metadata := ⟨size.toNat, rate.toNat⟩
  if args == ["internal"] then
    return s!"{shakeInternalSize state} {shakeInternalBlockSize state}"
  let initialized := shakeInit state
  let (blockSize, after) := shakeBlockSize state
  return s!"{initialized.outputLen} {initialized.rate} {blockSize} {after.outputLen} {after.rate}"
