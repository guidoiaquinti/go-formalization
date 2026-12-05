import GoDiff.Math.Bits.Tuple
import GoLean.IO.Discard

open GoLean.IO

private def reads : List Int → List (Nat × Option Int)
  | count :: failure :: rest =>
    (count.toNat, if failure = 0 then none else some failure) :: reads rest
  | _ => []

def main : IO Unit := runTuple fun row => do
  let mode :: payload := row | throw (IO.userError "expected discard operation and payload")
  if mode = 0 then
    let (n, failure) := discardWriteString payload
    return s!"{n} {failure.isNone}"
  else
    let (n, failure) := discardReadFrom (reads payload) 1
    return s!"{n} {failure.getD 0}"
