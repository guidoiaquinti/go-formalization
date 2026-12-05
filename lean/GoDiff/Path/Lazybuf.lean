import GoDiff.Math.Bits.Tuple
import GoLean.Path.Lazybuf

open GoLean.Path.Lazybuf

private def render (bytes : List Nat) : String :=
  ":" ++ String.intercalate "," (bytes.map toString)

def main : IO Unit := runTuple fun row => do
  let materialized :: length :: written :: i :: byte :: data := row
    | throw (IO.userError "expected buffer state and inputs")
  let source := (data.take length.toNat).map Int.toNat
  let storage := if materialized = 0 then none else some ((data.drop length.toNat).map Int.toNat)
  let buffer : Buffer := ⟨source, storage, written.toNat⟩
  let value := (index buffer i).elim "panic" toString
  let (next, failed) := append buffer byte.toNat
  return s!"{value} {render (string buffer)} {failed} {next.written} {next.storage.elim "-" render} {render (string next)}"
