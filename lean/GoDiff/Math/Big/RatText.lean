import GoLean.Math.Big.RatText
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big

private def wire (bytes : List UInt8) := String.intercalate "," (bytes.map (toString ·.toNat))

private def appendWire (a : RatTextAppend) := s!"{wire a.output}:{wire a.original}:{a.reused}"

def main : IO Unit := runTuple fun row => do
  let n :: d :: precision :: length :: raw := row | throw (IO.userError "expected rational text fixture")
  let backing ← raw.mapM fun b => return UInt8.ofNat (← wordInput 8 b).toNat
  let r : RatValue := ⟨n, d.toNat⟩
  let num := ratNum r
  let den := ratDenom r
  let (digits, exact) := ratFloatPrec r
  return String.intercalate "|" [s!"{num.value}:{num.shared}", s!"{den.value}:{den.shared}",
    appendWire (ratMarshal r backing length.toNat), ratString r, ratRatString r,
    appendWire (ratAppendText r backing length.toNat), wire (ratMarshalText r),
    ratFloatString r precision, s!"{digits}:{exact}"]
