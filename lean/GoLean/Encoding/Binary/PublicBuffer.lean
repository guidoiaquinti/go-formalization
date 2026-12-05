import GoLean.Encoding.Binary.FastCodec
import GoLean.Encoding.Binary.Ensure

namespace GoLean.Encoding.Binary

structure BufferResult (α : Type) where
  status : String
  count : Nat
  state : α

private def basicSize (kind : FastKind) (form : FastForm) (words : List Nat) : Nat :=
  match form with
  | .scalar | .pointer => fastWidth kind
  | .slice => words.length * fastWidth kind
  | .unsupported => 0

private def badType (kind : FastKind) (form : FastForm) : Bool :=
  kind == .unsupported || form == .unsupported

def binaryDecode (big namedByte : Bool) (kind : FastKind) (form : FastForm)
    (cells : List (BitVec 8)) (words : List Nat) : BufferResult (List Nat) :=
  let n := basicSize kind form words
  if badType kind form || (namedByte && form == .scalar) then ⟨"type", 0, words⟩
  else if cells.length < n then ⟨"short", 0, words⟩
  else if form = .scalar then ⟨"type", 0, words⟩
  else if n = 0 then ⟨"ok", 0, words⟩
  else
    let (status, values) := decodeFast big kind form cells words
    ⟨status, if status == "ok" then n else 0, values⟩

def binaryEncode (big : Bool) (kind : FastKind) (form : FastForm)
    (words : List Nat) (cells : List (BitVec 8)) : BufferResult (List (BitVec 8)) :=
  let n := basicSize kind form words
  if badType kind form then ⟨"type", 0, cells⟩
  else if cells.length < n then ⟨"short", 0, cells⟩
  else
    let (status, values) := encodeFast big kind form words cells
    ⟨status, n, values⟩

structure BufferAppend where
  status : String
  output : List (BitVec 8)
  backing : List (BitVec 8)
  allocated : Bool
  nilOutput : Bool

def binaryAppend (big : Bool) (kind : FastKind) (form : FastForm) (words : List Nat)
    (view : GoLean.Slices.GrowView (BitVec 8)) : BufferAppend :=
  if badType kind form then ⟨"type", [], view.cells, false, true⟩
  else
    let n := basicSize kind form words
    match ensure view (Int.ofNat n) with
    | .error _ => ⟨"bounds", [], view.cells, false, true⟩
    | .ok grown =>
      let (status, payload) := encodeFast big kind form words grown.position
      let out := grown.buffer.take view.length ++ payload
      let backing := if grown.allocated then view.cells else out ++ view.cells.drop out.length
      ⟨status, out, backing, grown.allocated, grown.nilBuffer⟩

theorem binaryDecode_short (big namedByte : Bool) (kind : FastKind) (form : FastForm)
    (cells : List (BitVec 8)) (words : List Nat)
    (known : (badType kind form || (namedByte && form == .scalar)) = false)
    (short : cells.length < basicSize kind form words) :
    (binaryDecode big namedByte kind form cells words).state = words := by
  simp [binaryDecode, known, short]

theorem binaryEncode_short (big : Bool) (kind : FastKind) (form : FastForm)
    (cells : List (BitVec 8)) (words : List Nat)
    (known : badType kind form = false) (short : cells.length < basicSize kind form words) :
    (binaryEncode big kind form words cells).state = cells := by
  simp [binaryEncode, known, short]

theorem binaryAppend_bad_type (big : Bool) (kind : FastKind) (words : List Nat)
    (view : GoLean.Slices.GrowView (BitVec 8)) :
    (binaryAppend big kind .unsupported words view).backing = view.cells := by
  simp [binaryAppend, badType]

/-- Preflight size uses the scalar width for a single value and the
length-scaled width for a slice. The width is the registered fast-path
size classification, including zero for an unsupported kind. -/
def bufferWidth (kind : FastKind) (form : FastForm) (words : List Nat) : Nat :=
  match form with
  | .scalar | .pointer => (intDataSize (.atom kind)).1
  | .slice => (intDataSize (.elements kind words.length)).1
  | .unsupported => 0

private theorem basicSize_width (kind : FastKind) (form : FastForm) (words : List Nat) :
    basicSize kind form words = bufferWidth kind form words := by
  cases form <;> simp [basicSize, bufferWidth, intDataSize, Nat.mul_comm]

private theorem badType_iff (kind : FastKind) (form : FastForm) :
    badType kind form = true ↔ kind = .unsupported ∨ form = .unsupported := by
  simp [badType]

/-- Every decode result is determined by preflight and the completed
fast-codec result. The latter supplies the exact changed values even
when it reports failure after decoding a prefix. -/
theorem binaryDecode_spec (big namedByte : Bool) (kind : FastKind) (form : FastForm)
    (cells : List (BitVec 8)) (words : List Nat) :
    binaryDecode big namedByte kind form cells words =
      let width := bufferWidth kind form words
      if kind = .unsupported ∨ form = .unsupported ∨ (namedByte = true ∧ form = .scalar) then
        ⟨"type", 0, words⟩
      else if width ≤ cells.length then
        match form with
        | .scalar => ⟨"type", 0, words⟩
        | _ =>
          if width = 0 then ⟨"ok", 0, words⟩
          else
            let result := decodeFast big kind form cells words
            ⟨result.1, if result.1 = "ok" then width else 0, result.2⟩
      else ⟨"short", 0, words⟩ := by
  have bad : (badType kind form || (namedByte && form == .scalar)) = true ↔
      kind = .unsupported ∨ form = .unsupported ∨ (namedByte = true ∧ form = .scalar) := by
    simp [badType_iff, or_assoc]
  simp only [binaryDecode, basicSize_width, bad, beq_iff_eq]
  by_cases unsupported : kind = .unsupported ∨ form = .unsupported ∨
      (namedByte = true ∧ form = .scalar)
  · simp [unsupported]
  · by_cases fits : bufferWidth kind form words ≤ cells.length
    · have room : ¬ cells.length < bufferWidth kind form words := Nat.not_lt_of_ge fits
      cases form <;> simp [fits, room]
    · have short : cells.length < bufferWidth kind form words := Nat.lt_of_not_ge fits
      simp [unsupported, fits, short]

/-- A successful preflight passes the entire destination to the codec.
A rejected preflight neither encodes a value nor changes the destination. -/
theorem binaryEncode_spec (big : Bool) (kind : FastKind) (form : FastForm)
    (words : List Nat) (cells : List (BitVec 8)) :
    binaryEncode big kind form words cells =
      let width := bufferWidth kind form words
      if kind = .unsupported ∨ form = .unsupported then ⟨"type", 0, cells⟩
      else if width ≤ cells.length then
        let result := encodeFast big kind form words cells
        ⟨result.1, width, result.2⟩
      else ⟨"short", 0, cells⟩ := by
  simp only [binaryEncode, basicSize_width, badType_iff]
  by_cases unsupported : kind = .unsupported ∨ form = .unsupported
  · simp [unsupported]
  · by_cases fits : bufferWidth kind form words ≤ cells.length
    · simp [unsupported, fits, Nat.not_lt_of_ge fits]
    · simp [unsupported, fits, Nat.lt_of_not_ge fits]

/-- The append result fixes the exact slice supplied to the encoding
delegate, including the initially hidden bytes. It records how reuse
writes the old backing and how allocation only changes the new buffer. -/
theorem binaryAppend_spec (big : Bool) (kind : FastKind) (form : FastForm) (words : List Nat)
    (view : GoLean.Slices.GrowView (BitVec 8)) (valid : view.length ≤ view.cells.length) :
    binaryAppend big kind form words view =
      if kind = .unsupported ∨ form = .unsupported then ⟨"type", [], view.cells, false, true⟩
      else
        let width := bufferWidth kind form words
        let extent := view.length + width
        let front := view.cells.take view.length
        let spare := view.cells.drop view.length
        if extent ≤ view.cells.length then
          let result := encodeFast big kind form words (spare.take width)
          let out := front ++ result.2
          ⟨result.1, out, out ++ view.cells.drop out.length, false, view.isNil⟩
        else
          let result := encodeFast big kind form words
            (spare ++ List.replicate (extent - view.cells.length) 0)
          ⟨result.1, front ++ result.2, view.cells, true, false⟩ := by
  simp only [binaryAppend, badType_iff, basicSize_width]
  by_cases unsupported : kind = .unsupported ∨ form = .unsupported
  · simp [unsupported]
  · simp only [unsupported, ↓reduceIte]
    generalize hwidth : bufferWidth kind form words = width
    have cast : Int.ofNat width = (width : Int) := rfl
    rw [cast]
    by_cases fits : view.length + width ≤ view.cells.length
    · rw [ensure_reuse _ _ fits]
      simp [fits, List.take_take, Nat.min_eq_left valid,
        Nat.min_eq_left (show view.length ≤ view.length + width by omega), List.drop_take]
    · have short : view.cells.length < view.length + width := Nat.lt_of_not_ge fits
      rw [ensure_allocate _ _ valid short]
      have length : (view.cells ++ List.replicate (view.length + width - view.cells.length) (0 : BitVec 8)).length =
          view.length + width := by simp; omega
      have full : (view.cells ++ List.replicate (view.length + width - view.cells.length) (0 : BitVec 8)).take
          (view.length + width) = view.cells ++ List.replicate (view.length + width - view.cells.length) (0 : BitVec 8) :=
        List.take_of_length_le (by rw [length]; exact Nat.le_refl _)
      simp only [fits, ↓reduceIte]
      rw [full]
      simp [List.take_append_of_le_length valid, List.drop_append_of_le_length valid]

end GoLean.Encoding.Binary
