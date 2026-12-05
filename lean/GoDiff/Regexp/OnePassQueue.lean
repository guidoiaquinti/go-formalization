import GoDiff.Math.Bits.Tuple
import GoLean.Regexp.OnePassQueue

open GoLean.Regexp.OnePassQueue

private def flag (value : Bool) : Nat := if value then 1 else 0
private def words (xs : List Nat) : String := "[" ++ String.intercalate "," (xs.map toString) ++ "]"
private def showQueue (s : State) : String :=
  s!"{s.size} {s.nextIndex} {words s.sparse} {words s.dense}"
private def writeResult (result : Bool × State) : String := s!"{flag result.1} {showQueue result.2}"

def main : IO Unit := runTuple fun row => do
  let requested :: capacity :: size :: cursor :: key :: storage := row
    | throw (IO.userError "expected queue fixture")
  let values := storage.map Int.toNat
  let state : State := ⟨values.take capacity.toNat, values.drop capacity.toNat, size.toNat, cursor.toNat⟩
  let constructed := ((newQueue requested).map showQueue).getD "panic"
  let (value, advanced) := next state
  return String.intercalate " | " [constructed, showQueue (clear state),
    s!"{flag (contains state key.toNat)} {flag (empty state)}",
    writeResult (insert state key.toNat), writeResult (insertNew state key.toNat),
    s!"{(value.map toString).getD "panic"} {showQueue advanced}"]
