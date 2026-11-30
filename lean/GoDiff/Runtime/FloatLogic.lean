import GoLean.Runtime.FloatLogic
import GoDiff.Math.Bits.Tuple

open GoLean.Runtime.FloatLogic

private def evaluate (width : Width) (a b : Int) : IO String := do
  let x ← wordInput width.bits a
  let y ← wordInput width.bits b
  return s!"{(forbits width x y).toNat}|{(fandbits width x y).toNat}"

def main : IO Unit := runTuple fun row => do
  match row with
  | [32, a, b] => evaluate .binary32 a b
  | [64, a, b] => evaluate .binary64 a b
  | _ => throw (IO.userError "expected 32 or 64 and two equal-width floating storage words")
