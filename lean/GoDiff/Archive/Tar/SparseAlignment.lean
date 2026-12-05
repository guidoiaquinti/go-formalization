import GoDiff.Math.Bits.Tuple
import GoLean.Archive.Tar.SparseAlignment

open GoLean.Archive.Tar

private def pairs : List Int → List SparseEntry
  | start :: length :: rest => ⟨start, length⟩ :: pairs rest
  | _ => []

def main : IO Unit := runTuple fun row => do
  let size :: wire := row | throw (IO.userError "expected sparse logical size and entries")
  let aligned := alignSparseEntries (pairs wire) size
  return String.intercalate " " (toString aligned.length ::
    aligned.flatMap (fun item => [toString item.offset, toString item.length]))
