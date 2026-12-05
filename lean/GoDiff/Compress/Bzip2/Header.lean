import GoDiff.Math.Bits.Tuple
import GoLean.Compress.Bzip2.Header

open GoLean.Compress.Bzip2

def main : IO Unit := runTuple fun row => do
  let magic :: table :: raw := row | throw (IO.userError "expected setup options and bytes")
  let input := raw.map Int.toNat
  let message := String.intercalate "," ((structuralError input).map toString)
  let fresh := newReader input true
  let start := { fresh with fileCRC := 42, blockSize := 7, tableSize := table.toNat }
  let (err, state) := readerSetup start (magic == 1)
  return s!"{fresh.bits.input.length}|{fresh.fileCRC}|{fresh.tableSize}|{err.getD "ok"}|{state.fileCRC}|{state.blockSize}|{state.tableSize}|{state.bits.input.length}|{state.bits.err}|{message}"
