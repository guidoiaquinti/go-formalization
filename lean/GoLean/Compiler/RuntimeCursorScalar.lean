import GoLean.Encoding.Binary.EndianPut

namespace GoLean.Compiler.RuntimeCursorScalar

/-- Observable scalar data from Go 1.27.0
    src/cmd/compile/internal/rttype/rttype.go:205–245, via
    src/cmd/compile/internal/objw/objw.go:17–57 and
    src/cmd/internal/obj/data.go:44–113. -/
structure Data where
  bytes : List (BitVec 8)
  size : Nat
  deriving DecidableEq

private def store (bigEndian : Bool) (width value offset : Nat) (data : Data) : Data :=
  let before := data.bytes.take offset ++ List.replicate (offset - data.bytes.length) 0
  let tail := data.bytes.drop offset
  let padded := tail ++ List.replicate (width - tail.length) 0
  let updated := (GoLean.Encoding.Binary.putWord bigEndian width value padded).2
  ⟨before ++ updated, max data.size (offset + width)⟩

def writeBool (value : Bool) (offset : Nat) (data : Data) : Data :=
  store false 1 (if value then 1 else 0) offset data

def writeUint8 (value : Nat) (offset : Nat) (data : Data) : Data :=
  store false 1 value offset data

def writeUint16 (bigEndian : Bool) (value offset : Nat) (data : Data) : Data :=
  store bigEndian 2 value offset data

def writeUint32 (bigEndian : Bool) (value offset : Nat) (data : Data) : Data :=
  store bigEndian 4 value offset data

private def twosComplement (width : Nat) (value : Int) : Nat :=
  (value % Int.ofNat (256 ^ width)).toNat

def writeInt32 (bigEndian : Bool) (value : Int) (offset : Nat) (data : Data) : Data :=
  store bigEndian 4 (twosComplement 4 value) offset data

def writeInt (bigEndian : Bool) (pointerBytes : Nat) (value : Int) (offset : Nat)
    (data : Data) : Data :=
  store bigEndian pointerBytes (twosComplement pointerBytes value) offset data

def writeUintptr (bigEndian : Bool) (pointerBytes value offset : Nat) (data : Data) : Data :=
  store bigEndian pointerBytes value offset data

theorem writeBool_true : writeBool true 1 ⟨[], 0⟩ = ⟨[0, 1], 2⟩ := rfl
theorem writeUint8_overwrite : writeUint8 97 1 ⟨[3, 4, 5], 3⟩ = ⟨[3, 97, 5], 3⟩ := rfl
theorem writeUint16_big : writeUint16 true 0x3412 0 ⟨[], 0⟩ = ⟨[0x34, 0x12], 2⟩ := rfl
theorem writeUint32_little : writeUint32 false 0x12345678 0 ⟨[], 0⟩ =
    ⟨[0x78, 0x56, 0x34, 0x12], 4⟩ := rfl
theorem writeInt32_negative : writeInt32 true (-2) 0 ⟨[], 0⟩ = ⟨[255, 255, 255, 254], 4⟩ := rfl
theorem writeInt_size (bigEndian : Bool) (pointerBytes offset : Nat) (value : Int) (data : Data) :
    (writeInt bigEndian pointerBytes value offset data).size = max data.size (offset + pointerBytes) :=
  rfl
theorem writeUintptr_truncates : writeUintptr false 4 0xAA12345678 0 ⟨[], 0⟩ =
    ⟨[0x78, 0x56, 0x34, 0x12], 4⟩ := rfl

end GoLean.Compiler.RuntimeCursorScalar
