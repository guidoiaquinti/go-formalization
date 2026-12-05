import GoDiff.Math.Bits.Tuple
import GoLean.Compress.Bzip2.ReadFlow

open GoLean.Compress.Bzip2

def main : IO Unit := runTuple fun row => do
  let mode :: capacity :: raw := row | throw (IO.userError "expected case header")
  let direct := mode == 1
  let header := newReader (raw.map Int.toNat) true
  let state : ReadFlow := {
    header := header
    setupDone := direct
    eof := mode == 2
    table := if mode == 3 then #[65] else #[]
    wantBlockCRC := if mode == 4 then 1 else 0 }
  let (result, err, next) := if direct || mode == 3 || mode == 4 then readerReadInternal capacity.toNat state
    else readerRead capacity.toNat state
  return s!"{result.length}|{err}|{next.setupDone}|{next.eof}|{next.header.bits.input.length}|{next.blockCRC.toNat}"
