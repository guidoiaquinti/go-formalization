import GoDiff.Math.Bits.Tuple
import GoLean.Archive.Tar.SparseMetadata

open GoLean.Archive.Tar

private def parseEntries : List Int → IO (List SparseEntry)
  | [] => pure []
  | offset :: length :: rest => (⟨offset, length⟩ :: ·) <$> parseEntries rest
  | _ => throw (IO.userError "incomplete entry")

def main : IO Unit := runTuple fun row => do
  let offset :: size :: start :: length :: payload := row
    | throw (IO.userError "expected sparse metadata profile")
  let entries ← parseEntries payload
  return s!"{blockPadding offset} {sparseEntryEndOffset ⟨start, length⟩} {validateSparseEntries entries size}"
