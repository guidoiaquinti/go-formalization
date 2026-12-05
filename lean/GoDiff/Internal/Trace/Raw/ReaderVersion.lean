import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Trace.Raw.ReaderVersion

open GoLean.Internal.Trace.Raw

def main : IO Unit := runTuple fun row => do
  let [n] := row | throw (IO.userError "expected one version")
  let v ← wordInput 32 n
  let stored := v.toNat.toUInt32
  return s!"{readerVersion ⟨stored⟩} {textReaderVersion ⟨stored⟩}"
