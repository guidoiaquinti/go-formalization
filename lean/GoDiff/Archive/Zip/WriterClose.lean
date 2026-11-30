import GoDiff.Math.Bits.Tuple
import GoLean.Archive.Zip.WriterClose

open GoLean.Archive.Zip

def main : IO Unit := runTuple fun row => do
  let closed :: last :: failure :: offset :: limit :: comment :: entries := row.splitOn (-2) |
    throw (IO.userError "expected writer state, comment and entries")
  let [closed] := closed | throw (IO.userError "expected closed state")
  let [last] := last | throw (IO.userError "expected last state")
  let [failure] := failure | throw (IO.userError "expected failure state")
  let [offset] := offset | throw (IO.userError "expected starting offset")
  let [limit] := limit | throw (IO.userError "expected output limit")
  let entries ← entries.mapM fun e => do
    let state :: name :: extra :: comment :: [] := e.splitOn (-3) |
      throw (IO.userError "expected header fields")
    let [creator, version, flags, method, clock, date, crc, compressed, raw, offset, external] :=
      state.map Int.toNat | throw (IO.userError "expected numeric header fields")
    pure ⟨creator, version, flags, method, clock, date, crc, compressed, raw, offset,
      external, name.map Int.toNat, extra.map Int.toNat, comment.map Int.toNat⟩
  let (err, closed, removed, bytes) := writerClose (closed != 0) (last != 0) (failure != 0)
    offset.toNat entries (comment.map Int.toNat) (if limit < 0 then none else some limit.toNat)
  return s!"{err}:{closed}:{removed}:{String.intercalate "," (bytes.map toString)}"
