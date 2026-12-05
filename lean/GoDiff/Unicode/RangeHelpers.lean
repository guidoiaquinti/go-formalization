import GoDiff.Math.Bits.Tuple
import GoLean.Unicode.RangeHelpers

open GoLean.Unicode.RangeIs

private def spans : List Int → IO (List Span)
  | [] => pure []
  | lo :: hi :: stride :: rest => do
    return (lo.toNat, hi.toNat, stride.toNat) :: (← spans rest)
  | _ => throw (IO.userError "expected range triples")

def main : IO Unit := runTuple fun row => do
  let mode :: r :: offset :: count :: fields := row
    | throw (IO.userError "expected mode, rune, offset, and BMP range count")
  let boundary := count.toNat * 3
  match mode with
  | 0 => return toString (is16 (← spans fields) r.toNat)
  | 1 => return toString (is32 (← spans fields) r.toNat)
  | 2 =>
    let t : Option Table ← if count < 0 then pure none else
      pure (some ⟨← spans (fields.take boundary), ← spans (fields.drop boundary)⟩)
    return (isExcludingLatin t offset.toNat r).elim "panic" toString
  | _ => throw (IO.userError "invalid helper mode")
