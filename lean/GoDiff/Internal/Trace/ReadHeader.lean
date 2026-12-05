import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Trace.Raw.NewReader

open GoLean.Internal.Trace.Version
open GoLean.Internal.Trace.Raw

def main : IO Unit := runTuple fun row => do
  let _ :: input := row | throw (IO.userError "expected header row")
  let bytes := input.map Int.toNat
  let (version, code) := readHeader bytes
  let specs := fun (v : BitVec 32) => if [22, 23, 25, 26].contains v.toNat then some v.toNat else none
  let (reader, readerCode) := newReader bytes 1 specs
  let result := match reader with
    | none => "-"
    | some (buffered, storedVersion, table) => s!"{buffered}:{storedVersion.toNat}:{table.getD 0}"
  return s!"{version.toNat} {code} {result} {readerCode}"
