import GoDiff.Math.Bits.Tuple
import GoLean.Unicode.RangeIs

open GoLean.Unicode.RangeIs

private def spans : List Int → IO (List Span)
  | [] => pure []
  | lo :: hi :: stride :: rest => do
    return (lo.toNat, hi.toNat, stride.toNat) :: (← spans rest)
  | _ => throw (IO.userError "expected range triples")

private def readTable (count : Int) (fields : List Int) : IO (Option Table) := do
  if count < 0 then return none
  let boundary := count.toNat * 3
  return some ⟨← spans (fields.take boundary), ← spans (fields.drop boundary)⟩

private def readTables : Nat → List Int → IO (List (Option Table))
  | 0, [] => pure []
  | remaining + 1, count :: size :: fields => do
    let table ← readTable count (fields.take size.toNat)
    return table :: (← readTables remaining (fields.drop size.toNat))
  | _, _ => throw (IO.userError "invalid table list")

private def render (result : Option Bool) : String := result.elim "panic" toString

def main : IO Unit := runTuple fun row => do
  let mode :: r :: count :: fields := row | throw (IO.userError "expected mode, rune and count")
  match mode with
  | 0 => return render (is (← readTable count fields) r)
  | 1 =>
    let tables ← readTables count.toNat fields
    return s!"{render (inTables r tables)} {render (isOneOf tables r)}"
  | _ => throw (IO.userError "invalid range comparison mode")
