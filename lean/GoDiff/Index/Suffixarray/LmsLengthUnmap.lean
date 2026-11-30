import GoLean.Index.Suffixarray.LmsLengthUnmap
import GoDiff.Math.Bits.Tuple

open GoLean.Index.Suffixarray

private def wire (s : Array (BitVec width)) : String :=
  String.intercalate "," (s.toList.map (toString ∘ BitVec.toInt))

private def suite
    (length : List Nat → Array (BitVec width) → Array (BitVec width))
    (unmap : List Nat → Array (BitVec width) → Nat → Nat → Array (BitVec width))
    (text permutation : List Nat) : String :=
  let n := text.length
  let seed := (List.replicate n (-7 : BitVec width) ++ [91,92]).toArray
  let sa := (permutation.map (BitVec.ofNat width) ++ (seed.toList.drop permutation.length)).toArray
  wire (length text seed) ++ "/" ++ wire (unmap text sa n permutation.length)

def main : IO Unit := runTuple fun row => do
  let n :: rest := row | throw (IO.userError "expected text size")
  let text := (rest.take n.toNat).map Int.toNat
  let wide := text.map (· * 524289)
  let permutation := (rest.drop n.toNat).map Int.toNat
  return suite lengthByte32 unmapByte32 text permutation ++ "|" ++
    suite lengthByte64 unmapByte64 text permutation ++ "|" ++
    suite length32 unmap32 wide permutation ++ "|" ++ suite length64 unmap64 wide permutation
