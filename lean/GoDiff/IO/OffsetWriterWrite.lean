import GoDiff.Math.Bits.Tuple
import GoLean.IO.NewOffsetWriter

open GoLean.IO

def main : IO Unit := runTuple fun row => do
  if let [base, cursor, relative, expectedOffset, n, err] := row then
    let state := { newOffsetWriter () base with offset := cursor }
    let write (actual : Int) : Nat × Option Int :=
      if actual = expectedOffset then (n.toNat, some err) else (0, some 9)
    let (request, count, problem, off) := offsetWriterWriteAt state relative write 2
    return s!"{(request.map toString).getD "none"} {count} {problem.getD 0} {off}"
  let [base, relative, n, err] := row | throw (IO.userError "expected offset-writer profile")
  let state := newOffsetWriter () base
  let failure := if err = 0 then none else some err
  let write (_ : Int) := (n.toNat, failure)
  let (request, count, problem, off) := offsetWriterWriteAt state relative write 2
  let (writeOffset, written, writeError, next) :=
    offsetWriterWrite { state with offset := off } write
  return s!"{(request.map toString).getD "none"} {count} {problem.getD 0} {off} | {writeOffset} {written} {writeError.getD 0} {next}"
