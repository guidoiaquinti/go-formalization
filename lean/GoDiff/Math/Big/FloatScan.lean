import GoLean.Math.Big.FloatScan
import GoLean.Math.Big.FloatBinaryFormat
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.FloatScan

private def wire (b : List Nat) : String := String.intercalate "," (b.map toString)

def main : IO Unit := runTuple fun row => do
  let p :: mode :: verb :: raw := row | throw (IO.userError "expected Float scan fixture")
  let r := scan p.toNat mode.toNat verb.toNat (raw.map Int.toNat)
  let state := r.state
  let text := GoLean.Math.Big.FloatBinaryFormat.text state .binary 0
  let value := String.ofList (text.map (Char.ofNat ∘ UInt8.toNat))
  return s!"{value}:{state.precision}:{state.mode}:{state.accuracy}|{wire (r.error.toUTF8.data.toList.map UInt8.toNat)}|{wire r.remaining}"
