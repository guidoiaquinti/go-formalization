import GoLean.Encoding.Gob.DecodeHelpers
import GoLean.Math.Bits.Reversal

namespace GoLean.Encoding.Gob

private def floatBits (payload : List Nat) : Option (UInt64 × List Nat) := do
  let (value,left) ← decoderDecodeSingle (0 :: payload)
  let unsigned := if value < 0 then -2*value-1 else 2*value
  let reversed := GoLean.Math.Bits.reverseBytes64 (BitVec.ofNat 64 unsigned.toNat)
  return (UInt64.ofNat reversed.toNat,payload.drop (payload.length-left))

private def outOfFloat32Range (bits : UInt64) : Bool :=
  let magnitude := bits &&& 0x7fffffffffffffff
  magnitude > 0x47efffffe0000000 && magnitude < 0x7ff0000000000000

private def narrowed (bits : UInt64) : UInt64 :=
  UInt64.ofNat (Float.ofBits bits).toFloat32.toBits.toNat

structure NumericResult where
  bits : List UInt64
  overflowed : Bool
  remaining : Nat

def decFloat32 (payload : List Nat) (prior : UInt64) : Option NumericResult := do
  let (bits,rest) ← floatBits payload
  if outOfFloat32Range bits then return ⟨[prior],true,rest.length⟩
  else return ⟨[narrowed bits],false,rest.length⟩

def decFloat64 (payload : List Nat) : Option NumericResult := do
  let (bits,rest) ← floatBits payload
  return ⟨[bits],false,rest.length⟩

def decComplex64 (payload : List Nat) (prior : List UInt64) : Option NumericResult := do
  let (re,rest) ← floatBits payload
  if outOfFloat32Range re then return ⟨prior,true,rest.length⟩
  let (im,tail) ← floatBits rest
  if outOfFloat32Range im then return ⟨prior,true,tail.length⟩
  return ⟨[narrowed re,narrowed im],false,tail.length⟩

def decComplex128 (payload : List Nat) : Option NumericResult := do
  let (re,rest) ← floatBits payload
  let (im,tail) ← floatBits rest
  return ⟨[re,im],false,tail.length⟩

structure OctetResult where
  bytes : List Nat
  remaining : Nat

def decString (payload : List Nat) : Option OctetResult := do
  let length :: rest := payload | none
  if length > rest.length then none
  else return ⟨rest.take length,rest.length-length⟩

def decUint8Slice (payload : List Nat) (capacity : Nat) : Option (OctetResult × Nat) := do
  let octets ← decString payload
  return (octets,max capacity octets.bytes.length)

theorem decFloat32_overflow :
    decFloat32 [248,255,255,255,255,255,255,239,127] 1 = some ⟨[1],true,0⟩ := rfl
theorem decFloat64_zero : decFloat64 [0] = some ⟨[0],false,0⟩ := rfl
theorem decComplex64_firstOverflow :
    decComplex64 [248,255,255,255,255,255,255,239,127,0] [1,2] =
      some ⟨[1,2],true,1⟩ := rfl
theorem decComplex128_zero : decComplex128 [0,0] = some ⟨[0,0],false,0⟩ := rfl
theorem decString_byte : decString [1,255] = some ⟨[255],0⟩ := rfl
theorem decUint8Slice_reuse : decUint8Slice [1,255] 3 = some (⟨[255],0⟩,3) := rfl

end GoLean.Encoding.Gob
