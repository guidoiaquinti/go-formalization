import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Gob.LookupTypeInfo

open GoLean.Encoding.Gob

private def view (code : Int) : TypeInfoView := fun key =>
  if code < 0 || key ≥ 3 then none
  else
    match (code.toNat / 4^key) % 4 with
    | 2 => some 1
    | 3 => some 2
    | _ => none

def main : IO Unit := runTuple fun row => do
  let [initial, published, key] := row
    | throw (IO.userError "expected initial and published map codes and a lookup key")
  let startup := if initial < 0 then none else some (view initial)
  return (gobLookupTypeInfo startup (view published) key.toNat).elim "-1" toString
