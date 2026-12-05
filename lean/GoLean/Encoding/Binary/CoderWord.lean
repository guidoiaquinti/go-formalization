import GoLean.Encoding.Binary.CoderByte
import GoLean.Encoding.Binary.EndianRead
import GoLean.Encoding.Binary.EndianPut

namespace GoLean.Encoding.Binary

inductive WordOrder
  | little
  | big
  | scripted (fail : Bool)
  | missing

structure WordCoderResult where
  status : String
  value : Int
  offset : Int
  cells : List (BitVec 8)
  call : Option Nat
  argument : Option Nat

private def runWord (state : ByteCoder) (order : WordOrder) (width : Nat)
    (input : Option Nat) : WordCoderResult :=
  let off := state.offset.toNat
  let failure := fun status => ⟨status, 0, state.offset, state.cells, none, none⟩
  -- The two-index slice uses capacity, unlike the single-byte index.
  if state.offset < 0 ∨ state.cells.length < off + width then failure "bounds"
  else
    match order with
    | .missing => failure "nil"
    | .scripted fail =>
      let cells := (state.cells.set off 165).set (state.cells.length - 1) 90
      let calls := some (state.cells.length - off)
      if fail then ⟨"callback", 0, state.offset, cells, calls, input⟩
      else ⟨"ok", Int.ofNat (256^width - 1), state.offset + width, cells, calls, input⟩
    | order =>
      let big := match order with | .big => true | _ => false
      let tail := state.cells.drop off
      let (value, cells) := match input with
        | none => ((readWord big width tail).getD 0, state.cells)
        | some word => (0, state.cells.take off ++ (putWord big width word tail).2)
      ⟨"ok", Int.ofNat value, state.offset + width, cells, none, none⟩

private def signedWord (width : Nat) (result : WordCoderResult) : WordCoderResult :=
  {result with value := (BitVec.ofInt (8 * width) result.value).toInt}

def decoderUint16 (s : ByteCoder) (o : WordOrder) := runWord s o 2 none
def decoderUint32 (s : ByteCoder) (o : WordOrder) := runWord s o 4 none
def decoderUint64 (s : ByteCoder) (o : WordOrder) := runWord s o 8 none
def decoderInt16 (s : ByteCoder) (o : WordOrder) := signedWord 2 (decoderUint16 s o)
def decoderInt32 (s : ByteCoder) (o : WordOrder) := signedWord 4 (decoderUint32 s o)
def decoderInt64 (s : ByteCoder) (o : WordOrder) := signedWord 8 (decoderUint64 s o)

def encoderUint16 (s : ByteCoder) (o : WordOrder) (x : BitVec 16) := runWord s o 2 (some x.toNat)
def encoderUint32 (s : ByteCoder) (o : WordOrder) (x : BitVec 32) := runWord s o 4 (some x.toNat)
def encoderUint64 (s : ByteCoder) (o : WordOrder) (x : BitVec 64) := runWord s o 8 (some x.toNat)
def encoderInt16 (s : ByteCoder) (o : WordOrder) (x : BitVec 16) := encoderUint16 s o x
def encoderInt32 (s : ByteCoder) (o : WordOrder) (x : BitVec 32) := encoderUint32 s o x
def encoderInt64 (s : ByteCoder) (o : WordOrder) (x : BitVec 64) := encoderUint64 s o x

theorem decoderUint16_bounds (s : ByteCoder) (o : WordOrder)
    (invalid : s.offset < 0 ∨ s.cells.length < s.offset.toNat + 2) :
    decoderUint16 s o = ⟨"bounds", 0, s.offset, s.cells, none, none⟩ := by
  simp [decoderUint16, runWord, invalid]

theorem decoderInt16_signed (s : ByteCoder) (o : WordOrder) :
    (decoderInt16 s o).value = (BitVec.ofInt 16 (decoderUint16 s o).value).toInt :=
  rfl

theorem encoderUint16_bounds (s : ByteCoder) (o : WordOrder) (x : BitVec 16)
    (invalid : s.offset < 0 ∨ s.cells.length < s.offset.toNat + 2) :
    encoderUint16 s o x = ⟨"bounds", 0, s.offset, s.cells, none, none⟩ := by
  simp [encoderUint16, runWord, invalid]

theorem encoderInt16_bits (s : ByteCoder) (o : WordOrder) (x : BitVec 16) :
    encoderInt16 s o x = encoderUint16 s o x :=
  rfl

theorem decoderUint32_bounds (s : ByteCoder) (o : WordOrder)
    (invalid : s.offset < 0 ∨ s.cells.length < s.offset.toNat + 4) :
    decoderUint32 s o = ⟨"bounds", 0, s.offset, s.cells, none, none⟩ := by
  simp [decoderUint32, runWord, invalid]

theorem decoderInt32_signed (s : ByteCoder) (o : WordOrder) :
    (decoderInt32 s o).value = (BitVec.ofInt 32 (decoderUint32 s o).value).toInt :=
  rfl

theorem encoderUint32_bounds (s : ByteCoder) (o : WordOrder) (x : BitVec 32)
    (invalid : s.offset < 0 ∨ s.cells.length < s.offset.toNat + 4) :
    encoderUint32 s o x = ⟨"bounds", 0, s.offset, s.cells, none, none⟩ := by
  simp [encoderUint32, runWord, invalid]

theorem encoderInt32_bits (s : ByteCoder) (o : WordOrder) (x : BitVec 32) :
    encoderInt32 s o x = encoderUint32 s o x :=
  rfl

theorem decoderUint64_bounds (s : ByteCoder) (o : WordOrder)
    (invalid : s.offset < 0 ∨ s.cells.length < s.offset.toNat + 8) :
    decoderUint64 s o = ⟨"bounds", 0, s.offset, s.cells, none, none⟩ := by
  simp [decoderUint64, runWord, invalid]

theorem decoderInt64_signed (s : ByteCoder) (o : WordOrder) :
    (decoderInt64 s o).value = (BitVec.ofInt 64 (decoderUint64 s o).value).toInt :=
  rfl

theorem encoderUint64_bounds (s : ByteCoder) (o : WordOrder) (x : BitVec 64)
    (invalid : s.offset < 0 ∨ s.cells.length < s.offset.toNat + 8) :
    encoderUint64 s o x = ⟨"bounds", 0, s.offset, s.cells, none, none⟩ := by
  simp [encoderUint64, runWord, invalid]

theorem encoderInt64_bits (s : ByteCoder) (o : WordOrder) (x : BitVec 64) :
    encoderInt64 s o x = encoderUint64 s o x :=
  rfl

/-- ByteOrder observes the requested width and the capacity remaining after
the cursor. In the scripted cases its writes are committed even on panic. -/
private def wordResult (s : ByteCoder) (o : WordOrder) (width : Nat)
    (argument : Option Nat) : WordCoderResult :=
  let off := s.offset.toNat
  if 0 ≤ s.offset ∧ off + width ≤ s.cells.length then
    match o with
    | .missing => ⟨"nil", 0, s.offset, s.cells, none, none⟩
    | .scripted reject =>
      let changed := (s.cells.set off 165).set (s.cells.length - 1) 90
      let capacity := some (s.cells.length - off)
      if reject then ⟨"callback", 0, s.offset, changed, capacity, argument⟩
      else ⟨"ok", Int.ofNat (256^width - 1), s.offset + width, changed, capacity, argument⟩
    | .little | .big =>
      let bigEndian := match o with | .big => true | _ => false
      match argument with
      | none =>
        let bytes := (s.cells.drop off).take width
        let mostSignificantFirst := if bigEndian then bytes else bytes.reverse
        let value := mostSignificantFirst.foldl (fun word byte => word * 256 + byte.toNat) 0
        ⟨"ok", Int.ofNat value, s.offset + width, s.cells, none, none⟩
      | some word =>
        let encoded := (List.range width).map fun i =>
          BitVec.ofNat 8 (word / 256^(if bigEndian then width - 1 - i else i))
        ⟨"ok", 0, s.offset + width, s.cells.take off ++ encoded ++ s.cells.drop (off + width),
          none, none⟩
  else ⟨"bounds", 0, s.offset, s.cells, none, none⟩

private theorem runWord_spec (s : ByteCoder) (o : WordOrder) (width : Nat)
    (argument : Option Nat) :
    runWord s o width argument = wordResult s o width argument := by
  by_cases valid : 0 ≤ s.offset ∧ s.offset.toNat + width ≤ s.cells.length
  · have notBounds : ¬ (s.offset < 0 ∨ s.cells.length < s.offset.toNat + width) := by omega
    have fits : ¬ s.cells.length - s.offset.toNat < width := by omega
    cases o <;> cases argument <;>
      simp [runWord, wordResult, valid, notBounds, readWord, putWord, fits, Nat.mul_comm _ 256,
        List.append_assoc, List.drop_drop] <;> rfl
  · have bounds : s.offset < 0 ∨ s.cells.length < s.offset.toNat + width := by omega
    simp [runWord, wordResult, valid, bounds]

theorem decoderUint16_spec (s : ByteCoder) (o : WordOrder) :
    decoderUint16 s o = wordResult s o 2 none :=
  runWord_spec s o 2 none

theorem decoderInt16_spec (s : ByteCoder) (o : WordOrder) :
    decoderInt16 s o =
      let result := wordResult s o 2 none
      {result with value := (BitVec.ofInt 16 result.value).toInt} := by
  rw [decoderInt16, decoderUint16_spec]
  rfl

theorem encoderUint16_spec (s : ByteCoder) (o : WordOrder) (x : BitVec 16) :
    encoderUint16 s o x = wordResult s o 2 (some x.toNat) :=
  runWord_spec s o 2 (some x.toNat)

theorem encoderInt16_spec (s : ByteCoder) (o : WordOrder) (x : BitVec 16) :
    encoderInt16 s o x = wordResult s o 2 (some x.toNat) :=
  encoderUint16_spec s o x

theorem decoderUint32_spec (s : ByteCoder) (o : WordOrder) :
    decoderUint32 s o = wordResult s o 4 none :=
  runWord_spec s o 4 none

theorem decoderInt32_spec (s : ByteCoder) (o : WordOrder) :
    decoderInt32 s o =
      let result := wordResult s o 4 none
      {result with value := (BitVec.ofInt 32 result.value).toInt} := by
  rw [decoderInt32, decoderUint32_spec]
  rfl

theorem encoderUint32_spec (s : ByteCoder) (o : WordOrder) (x : BitVec 32) :
    encoderUint32 s o x = wordResult s o 4 (some x.toNat) :=
  runWord_spec s o 4 (some x.toNat)

theorem encoderInt32_spec (s : ByteCoder) (o : WordOrder) (x : BitVec 32) :
    encoderInt32 s o x = wordResult s o 4 (some x.toNat) :=
  encoderUint32_spec s o x

theorem decoderUint64_spec (s : ByteCoder) (o : WordOrder) :
    decoderUint64 s o = wordResult s o 8 none :=
  runWord_spec s o 8 none

theorem decoderInt64_spec (s : ByteCoder) (o : WordOrder) :
    decoderInt64 s o =
      let result := wordResult s o 8 none
      {result with value := (BitVec.ofInt 64 result.value).toInt} := by
  rw [decoderInt64, decoderUint64_spec]
  rfl

theorem encoderUint64_spec (s : ByteCoder) (o : WordOrder) (x : BitVec 64) :
    encoderUint64 s o x = wordResult s o 8 (some x.toNat) :=
  runWord_spec s o 8 (some x.toNat)

theorem encoderInt64_spec (s : ByteCoder) (o : WordOrder) (x : BitVec 64) :
    encoderInt64 s o x = wordResult s o 8 (some x.toNat) :=
  encoderUint64_spec s o x

end GoLean.Encoding.Binary
