import GoDiff.Math.Bits.Tuple
import GoLean.Archive.Zip.FlatePoolMethods

open GoLean.Archive.Zip

def main : IO Unit := runTuple fun row => do
  let [writer, live, count, operationError, closeError] := row |
    throw (IO.userError "expected wrapper, liveness and delegate receipts")
  let operation := if writer == 0 then pooledFlateRead else pooledFlateWrite
  let close := if writer == 0 then pooledFlateReaderClose else pooledFlateWriterClose
  let (n, opError, retained) := operation (live != 0) count.toNat operationError.toNat
  let (err, remaining, called) := close (live != 0) closeError.toNat
  return s!"{n}:{opError}:{retained}:{err}:{remaining}:{called}"
