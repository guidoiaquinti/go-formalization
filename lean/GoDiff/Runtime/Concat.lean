import GoLean.Runtime.Concat
import GoDiff.Math.Bits.Tuple

open GoLean.Runtime.Concat

private def decode : Nat → List Int → List Operand
  | 0, _ => []
  | fuel + 1, size :: rest =>
    ⟨(rest.take size.toNat).map Int.toNat, false⟩ :: decode fuel (rest.drop size.toNat)
  | _, _ => []

private def applyWrapper (buf : Bool) (mode : Int) (xs : List Operand) : IO Result :=
  match mode, xs with
  | 0, xs => pure (concatstrings buf xs)
  | 5, xs => pure (concatbytes buf xs)
  | 1, [a, b] => pure (concatstring2 buf a b)
  | 2, [a, b, c] => pure (concatstring3 buf a b c)
  | 3, [a, b, c, d] => pure (concatstring4 buf a b c d)
  | 4, [a, b, c, d, e] => pure (concatstring5 buf a b c d e)
  | 6, [a, b] => pure (concatbyte2 buf a b)
  | 7, [a, b, c] => pure (concatbyte3 buf a b c)
  | 8, [a, b, c, d] => pure (concatbyte4 buf a b c d)
  | 9, [a, b, c, d, e] => pure (concatbyte5 buf a b c d e)
  | _, _ => throw (IO.userError "invalid concatenation wrapper fixture")

def main : IO Unit := runTuple fun row => do
  let mode :: scratch :: count :: rest := row | throw (IO.userError "invalid concatenation fixture")
  let result ← applyWrapper (scratch != 0) mode (decode count.toNat rest)
  let storage := match result.storage with
    | .empty => 0
    | .operand => 1
    | .scratch => 2
    | .fresh => 3
  return s!"{storage}|{result.clearsScratch}|{String.intercalate "," (result.bytes.map toString)}"
