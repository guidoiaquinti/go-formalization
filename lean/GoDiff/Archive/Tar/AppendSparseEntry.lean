import GoDiff.Math.Bits.Tuple
import GoLean.Archive.Tar.AppendSparseEntry

open GoLean.Archive.Tar

private def pairs : List Int → List SparseEntry
  | offset :: length :: rest => ⟨offset, length⟩ :: pairs rest
  | _ => []

private def render (entry : SparseEntry) : String :=
  s!"{entry.offset} {entry.length}"

def main : IO Unit := runTuple fun row => do
  let mode :: offset :: length :: remaining := row
    | throw (IO.userError "expected append mode and entry")
  let entries ← if mode = 0 then pure (pairs remaining)
    else match remaining with
      | [count, repeatedOffset, repeatedLength] =>
        pure (List.replicate count.toNat ⟨repeatedOffset, repeatedLength⟩)
      | _ => throw (IO.userError "expected repeated entry description")
  return match appendSparseEntry entries ⟨offset, length⟩ with
  | .error .tooLong => "too-long"
  | .ok out =>
    if mode = 0 then String.intercalate " " ("ok" :: out.map render)
    else
      let first := (out.head?).map render |>.getD "missing"
      let last := (out.getLast?).map render |>.getD "missing"
      s!"ok {out.length} {first} {last}"
