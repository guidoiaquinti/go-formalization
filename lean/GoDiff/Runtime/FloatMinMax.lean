import GoLean.Runtime.FloatMinMax
import GoDiff.Math.Bits.Tuple

open GoLean.Runtime.FloatMinMax

def main : IO Unit := runTuple fun row => do
  match row with
  | [32, a, b] =>
    let x ← wordInput 32 a
    let y ← wordInput 32 b
    return s!"{(fmin .binary32 x y).toNat}|{(fmax .binary32 x y).toNat}|{(fmin32 x y).toNat}|{(fmax32 x y).toNat}"
  | [64, a, b] =>
    let x ← wordInput 64 a
    let y ← wordInput 64 b
    return s!"{(fmin .binary64 x y).toNat}|{(fmax .binary64 x y).toNat}|{(fmin64 x y).toNat}|{(fmax64 x y).toNat}"
  | _ => throw (IO.userError "expected width and two float storage words")
