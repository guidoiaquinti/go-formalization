import GoDiff.Math.Bits.Tuple
import GoLean.IO.ReadFull

open GoLean.IO

private def steps : List Int → List (Nat × Option ReadFailure)
  | count :: tag :: rest =>
    let failure := if tag == 1 then some ReadFailure.eof else if tag == 2 then some .other else none
    (count.toNat, failure) :: steps rest
  | _ => []

def main : IO Unit := runTuple fun row => do
  let mode :: size :: threshold :: script := row | throw (IO.userError "expected buffer size and read script")
  let (n, result) := if mode == 0 then readFull size.toNat (steps script)
    else readAtLeast size.toNat threshold (steps script)
  let tag := match result with
    | none => 0
    | some .eof => 1
    | some .other => 2
    | some .unexpectedEOF => 3
    | some .shortBuffer => 4
  return s!"{n} {tag}"
