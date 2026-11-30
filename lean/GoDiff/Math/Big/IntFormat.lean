import GoLean.Math.Big.IntFormat
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.IntFormat
open GoLean.Math.Big.IntText (Bytes)

private def wire (b : Bytes) : String :=
  let hex := "0123456789abcdef".toList.toArray
  String.ofList (b.flatMap fun v => [hex[v/16]!,hex[v%16]!])

def main : IO Unit := runTuple fun row => do
  let n :: nilValue :: verb :: flags :: width :: precision :: count :: raw := row |
    throw (IO.userError "expected formatting parameters")
  let bit := flags.toNat.testBit
  let f : Flags := ⟨bit 0,bit 1,bit 2,bit 3,bit 4⟩
  let opt := fun x : Int => if x < 0 then none else some x.toNat
  let value := if nilValue == 0 then some n else none
  let direct := intFormat value (Char.ofNat verb.toNat) f (opt width) (opt precision)
  return wire direct ++ "|" ++ wire (writeMultiple (raw.map Int.toNat) count)
