import GoLean.Math.Big.FloatUnmarshal
import GoLean.Math.Big.FloatBinaryFormat
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.FloatUnmarshal

def main : IO Unit := runTuple fun row => do
  let precision :: mode :: raw := row | throw (IO.userError "expected Float unmarshal fixture")
  let (state, err) := unmarshalText (raw.map Int.toNat) precision.toNat mode.toNat
  let text := GoLean.Math.Big.FloatBinaryFormat.text state .binary 0
  let value := String.ofList (text.map (Char.ofNat ∘ UInt8.toNat))
  let wire := String.intercalate "," (err.toUTF8.data.toList.map (toString ∘ UInt8.toNat))
  return s!"{value}:{state.precision}:{state.mode}:{state.accuracy}|{wire}"
