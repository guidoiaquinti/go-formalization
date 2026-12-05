import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Coverage.SliceWriter

open GoLean.Internal.Coverage.SliceWriter

private def render (bytes : List Nat) := String.intercalate "," (bytes.map toString)

def main : IO Unit := runTuple fun row => do
  let start :: shift :: whence :: capacity :: initialLength :: bytes := row
    | throw (IO.userError "expected seek and buffer inputs")
  let bytes := bytes.map Int.toNat
  let state : WriteSeeker := ⟨bytes.take initialLength.toNat,BitVec.ofInt 64 start⟩
  let (sought,position,code,invalid) := seek state (BitVec.ofInt 64 shift) whence
  let (written,n) := write sought (bytes.drop initialLength.toNat)
  let (readState,destination,m) := read sought (List.replicate capacity.toNat 165)
  return s!"{position} {code} {invalid} {sought.offset.toInt} / {n} {written.offset.toInt}:{render (bytesWritten written)} / {m} {readState.offset.toInt}:{render destination}"
