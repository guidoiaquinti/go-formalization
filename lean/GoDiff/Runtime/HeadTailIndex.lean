import GoLean.Runtime.HeadTailIndex
import GoDiff.Math.Bits.Tuple

open GoLean.Runtime.HeadTailIndex

def main : IO Unit := runTuple fun row => do
  let [h, t, x, old, new] := row | throw (IO.userError "expected head, tail, packed word, old and new")
  let packed := makeHeadTailIndex (← wordInput 32 h) (← wordInput 32 t)
  let x ← wordInput 64 x
  let old ← wordInput 64 old
  let new ← wordInput 64 new
  let (high, low) := split x
  let (ok, after) := cas x old new
  return s!"{packed.toNat}|{(head x).toNat}|{(tail x).toNat}|{high.toNat},{low.toNat}|{(load x).toNat}|{ok},{after.toNat}|{(incHead x).toNat}|{(decHead x).toNat}|{(reset x).toNat}"
