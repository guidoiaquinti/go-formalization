import GoLean.Runtime.PallocData
import GoDiff.Math.Bits.Tuple

open GoLean.Runtime.PallocData

private def receipt (d : Data) : String :=
  String.intercalate "," ((d.allocated ++ d.scavenged).map toString)

def main : IO Unit := runTuple fun row => do
  match row with
  | index :: count :: raw =>
    let words := raw.map (·.toNat.toUInt64)
    let d : Data := ⟨words.take 8, words.drop 8⟩
    return receipt (allocRange d index.toNat count.toNat) ++ "|" ++ receipt (allocAll d)
  | _ => throw (IO.userError "missing palloc data bitmap fixture")
