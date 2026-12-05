import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.MakeInt

open GoLean.Reflect

def main : IO Unit := runTuple fun row => do
  let [target, readOnly, kind, size, bits] := row
    | throw (IO.userError "expected target, permissions, integer kind, size and input word")
  let result := makeInt (readOnly == 1) bits.toNat size.toNat kind.toNat target.toNat
  let observed := if kind.toNat ≤ 6 then
      (valueInt kind.toNat (8 * size.toNat) result.word).map toString
    else (valueUint kind.toNat (8 * size.toNat) result.word).map toString
  let some word := observed | throw (IO.userError "expected an integer kind")
  return s!"{result.target} {result.flags} {word}"
