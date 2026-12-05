import GoDiff.Math.Bits.Tuple
import GoLean.Archive.Tar.SparseInvert

open GoLean.Archive.Tar

private def pairs : List Int → List SparseEntry
  | start :: length :: rest => ⟨start, length⟩ :: pairs rest
  | _ => []

def main : IO Unit := runTuple fun row => do
  let size :: wire := row | throw (IO.userError "expected sparse logical size and entries")
  let inverted := invertSparseEntries (pairs wire) size
  return String.intercalate " " (toString inverted.length ::
    inverted.flatMap (fun item => [toString item.offset, toString item.length]))
