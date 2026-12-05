import Init.Data.List.Nat.TakeDrop

namespace GoLean.Encoding.Binary

structure ByteCoder where
  cells : List (BitVec 8)
  length : Nat
  offset : Int

def decoderUint8 (s : ByteCoder) : Option (BitVec 8 × Int) :=
  if s.offset < 0 ∨ s.length ≤ s.offset.toNat then none
  else (s.cells[s.offset.toNat]?).map fun byte => (byte, s.offset + 1)

def decoderBool (s : ByteCoder) : Option (Bool × Int) :=
  (decoderUint8 s).map fun (byte, offset) => (byte != 0, offset)

def decoderInt8 (s : ByteCoder) : Option (Int × Int) :=
  (decoderUint8 s).map fun (byte, offset) => (byte.toInt, offset)

def encoderUint8 (s : ByteCoder) (byte : BitVec 8) : Option (List (BitVec 8) × Int) :=
  if s.offset < 0 ∨ s.length ≤ s.offset.toNat then none
  else some (s.cells.set s.offset.toNat byte, s.offset + 1)

def encoderBool (s : ByteCoder) (value : Bool) : Option (List (BitVec 8) × Int) :=
  encoderUint8 s (if value then 1 else 0)

def encoderInt8 (s : ByteCoder) (byte : BitVec 8) : Option (List (BitVec 8) × Int) :=
  encoderUint8 s byte

theorem decoderUint8_in_bounds (s : ByteCoder) (byte : BitVec 8)
    (nonnegative : 0 ≤ s.offset) (bounds : s.offset.toNat < s.length)
    (cell : s.cells[s.offset.toNat]? = some byte) :
    decoderUint8 s = some (byte, s.offset + 1) := by
  simp [decoderUint8, Int.not_lt.mpr nonnegative, Nat.not_le.mpr bounds, cell]

theorem decoderBool_nonzero (s : ByteCoder) (byte : BitVec 8) (offset : Int)
    (read : decoderUint8 s = some (byte, offset)) :
    decoderBool s = some (byte != 0, offset) := by simp [decoderBool, read]

theorem decoderInt8_signed (s : ByteCoder) (byte : BitVec 8) (offset : Int)
    (read : decoderUint8 s = some (byte, offset)) :
    decoderInt8 s = some (byte.toInt, offset) := by simp [decoderInt8, read]

theorem encoderUint8_in_bounds (s : ByteCoder) (byte : BitVec 8)
    (nonnegative : 0 ≤ s.offset) (bounds : s.offset.toNat < s.length) :
    encoderUint8 s byte = some (s.cells.set s.offset.toNat byte, s.offset + 1) := by
  simp [encoderUint8, Int.not_lt.mpr nonnegative, Nat.not_le.mpr bounds]

theorem encoderBool_canonical (s : ByteCoder) (value : Bool) :
    encoderBool s value = encoderUint8 s (if value then 1 else 0) :=
  rfl

theorem encoderInt8_bits (s : ByteCoder) (byte : BitVec 8) :
    encoderInt8 s byte = encoderUint8 s byte :=
  rfl

/-- The modeled slice length is at most the size of the original backing.
An absent result is the pre-access bounds failure. -/
theorem decoderUint8_spec (s : ByteCoder) (valid : s.length ≤ s.cells.length) :
    decoderUint8 s =
      if 0 ≤ s.offset ∧ s.offset.toNat < s.length then
        some (s.cells[s.offset.toNat]?.getD 0, s.offset + 1)
      else none := by
  by_cases h : s.offset < 0
  · simp [decoderUint8, h, Int.not_le.mpr h]
  · have nonnegative : 0 ≤ s.offset := Int.le_of_not_gt h
    by_cases bounds : s.offset.toNat < s.length
    · have cell : s.offset.toNat < s.cells.length := Nat.lt_of_lt_of_le bounds valid
      simp [decoderUint8, nonnegative, bounds, Nat.not_le.mpr bounds, getElem?_pos s.cells s.offset.toNat cell]
    · simp [decoderUint8, h, nonnegative, bounds, Nat.le_of_not_gt bounds]

theorem decoderBool_spec (s : ByteCoder) (valid : s.length ≤ s.cells.length) :
    decoderBool s =
      if 0 ≤ s.offset ∧ s.offset.toNat < s.length then
        some (s.cells[s.offset.toNat]?.getD 0 != 0, s.offset + 1)
      else none := by
  simp only [decoderBool, decoderUint8_spec s valid]
  split <;> rfl

theorem decoderInt8_spec (s : ByteCoder) (valid : s.length ≤ s.cells.length) :
    decoderInt8 s =
      if 0 ≤ s.offset ∧ s.offset.toNat < s.length then
        some ((s.cells[s.offset.toNat]?.getD 0).toInt, s.offset + 1)
      else none := by
  simp only [decoderInt8, decoderUint8_spec s valid]
  split <;> rfl

/-- Only the addressed byte changes on success, including when the modeled
backing extends past the visible slice length. -/
theorem encoderUint8_spec (s : ByteCoder) (byte : BitVec 8)
    (valid : s.length ≤ s.cells.length) :
    encoderUint8 s byte =
      if 0 ≤ s.offset ∧ s.offset.toNat < s.length then
        some (s.cells.take s.offset.toNat ++ byte :: s.cells.drop (s.offset.toNat + 1),
          s.offset + 1)
      else none := by
  by_cases h : s.offset < 0
  · simp [encoderUint8, h, Int.not_le.mpr h]
  · have nonnegative : 0 ≤ s.offset := Int.le_of_not_gt h
    by_cases bounds : s.offset.toNat < s.length
    · have cell : s.offset.toNat < s.cells.length := Nat.lt_of_lt_of_le bounds valid
      simp [encoderUint8, nonnegative, bounds, Nat.not_le.mpr bounds,
        List.set_eq_take_append_cons_drop, cell]
    · simp [encoderUint8, h, nonnegative, bounds, Nat.le_of_not_gt bounds]

theorem encoderBool_spec (s : ByteCoder) (value : Bool) (valid : s.length ≤ s.cells.length) :
    encoderBool s value =
      if 0 ≤ s.offset ∧ s.offset.toNat < s.length then
        some (s.cells.take s.offset.toNat ++
          (if value then 1 else 0) :: s.cells.drop (s.offset.toNat + 1), s.offset + 1)
      else none :=
  encoderUint8_spec s _ valid

theorem encoderInt8_spec (s : ByteCoder) (byte : BitVec 8) (valid : s.length ≤ s.cells.length) :
    encoderInt8 s byte =
      if 0 ≤ s.offset ∧ s.offset.toNat < s.length then
        some (s.cells.take s.offset.toNat ++ byte :: s.cells.drop (s.offset.toNat + 1),
          s.offset + 1)
      else none :=
  encoderUint8_spec s byte valid

end GoLean.Encoding.Binary
