import GoLean.Crypto.HashMetadata
import GoDiff.Math.Bits.Tuple

open GoLean.Crypto

private def evaluate (width : Nat) (input : Int) : IO String := do
  let hash ← wordInput width input
  let size := (hashSize hash).map toString |>.getD "panic"
  return s!"{(hashFunc hash).toNat} {size}"

def main : IO Unit := runTuple fun row => do
  match row with
  | [32, input] => evaluate 32 input
  | [64, input] => evaluate 64 input
  | _ => throw (IO.userError "expected a word width and hash identifier")
