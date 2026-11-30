import GoLean.Index.Suffixarray.AssignID
import GoDiff.Math.Bits.Tuple

open GoLean.Index.Suffixarray

private def initial (len : Nat) (order : List Nat) : Array (BitVec width) :=
  ((List.replicate (len-order.length) 0) ++ (order.map (BitVec.ofNat width)) ++ [91,92]).toArray

private def wire (r : Nat × Array (BitVec width)) : String :=
  s!"{r.1}:{String.intercalate "," (r.2.toList.map (toString ∘ BitVec.toInt))}"

def main : IO Unit := runTuple fun row => do
  let len :: raw := row | throw (IO.userError "expected text length")
  let text := (raw.take len.toNat).map Int.toNat
  let order := (raw.drop len.toNat).map Int.toNat
  let ints := text.map (· * 524289)
  let a := assignIDByte32 text order (lengthByte32 text (initial text.length order))
  let b := assignIDByte64 text order (lengthByte64 text (initial text.length order))
  let c := assignID32 ints order (length32 ints (initial text.length order))
  let d := assignID64 ints order (length64 ints (initial text.length order))
  return String.intercalate "|" [wire a,wire b,wire c,wire d]
