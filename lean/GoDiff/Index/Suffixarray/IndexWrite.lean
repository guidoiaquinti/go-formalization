import GoLean.Index.Suffixarray.IndexWrite
import GoDiff.Math.Bits.Tuple

open GoLean.Index.Suffixarray

private def hex (n : Nat) : Char := Char.ofNat (if n < 10 then n+48 else n+87)

private def wire (xs : List (BitVec 8)) : String :=
  String.ofList (xs.flatMap fun x => [hex (x.toNat/16),hex (x.toNat%16)])

def main : IO Unit := runTuple fun row => do
  let failed :: count :: raw := row | throw (IO.userError "expected in-memory index write")
  let len := count.toNat
  let trace := indexWrite ((raw.take len).map (BitVec.ofInt 8)) ((raw.drop len).map Int.toNat) failed.toNat
  return s!"{trace.failed}/{String.intercalate "/" (trace.offered.map wire)}"
