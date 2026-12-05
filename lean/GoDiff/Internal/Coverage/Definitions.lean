import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Coverage.Definitions

open GoLean.Internal.Coverage

def main : IO Unit := runTuple fun row => do
  let mode :: value :: bytes := row
    | throw (IO.userError "expected enum, signed word and path bytes")
  let path := String.ofList (bytes.map fun b => Char.ofNat b.toNat)
  return s!"{counterModeString mode.toNat} {counterGranularityString mode.toNat} {parseCounterMode path} {(round4 (BitVec.ofInt 64 value)).toInt} {hardCodedPkgID path}"
