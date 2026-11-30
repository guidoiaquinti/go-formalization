import GoDiff.Math.Bits.Tuple
import GoLean.Archive.Zip.WriterCreate

open GoLean.Archive.Zip

def main : IO Unit := runTuple fun row => do
  let outcome :: input := row | throw (IO.userError "expected a delegate result and name bytes")
  let (request, result) := writerCreate (input.map Int.toNat) fun request => (request, outcome)
  let name := String.intercalate "," (request.name.map toString)
  return s!"{request.method}:{result}:{name}"
