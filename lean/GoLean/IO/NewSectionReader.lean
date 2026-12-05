namespace GoLean.IO

structure SectionReaderState (α : Type) where
  reader : α
  base : Int
  offset : Int
  limit : Int
  length : Int

private def wrapInt64 (value : Int) : Int :=
  (value + 2^63) % 2^64 - 2^63

/-- Go 1.27.0 io/io.go:486–498. Both arithmetic operations in the
overflow guard and limit calculation use Go int64 semantics. -/
def newSectionReader (reader : α) (offset length : Int) : SectionReaderState α :=
  let maximum : Int := 2^63 - 1
  let limit := if offset ≤ wrapInt64 (maximum - length) then
    wrapInt64 (offset + length) else maximum
  ⟨reader, offset, offset, limit, length⟩

theorem newSectionReader_fields (reader : α) (offset length : Int) :
    (newSectionReader reader offset length).reader = reader ∧
    (newSectionReader reader offset length).base = offset ∧
    (newSectionReader reader offset length).offset = offset ∧
    (newSectionReader reader offset length).length = length := by
  simp [newSectionReader]

theorem newSectionReader_clamps (reader : α) (offset length : Int)
    (overflow : wrapInt64 (2^63 - 1 - length) < offset) :
    (newSectionReader reader offset length).limit = 2^63 - 1 := by
  simp only [newSectionReader, Int.not_le.mpr overflow, ite_false]

/-- For sums and differences of signed 64-bit operands, at most one
addition or subtraction of the modulus is required. -/
def sectionInt64Spec (value : Int) : Int :=
  if value < -(2^63) then value + 2^64
  else if 2^63 ≤ value then value - 2^64
  else value

private theorem wrapInt64_oneStep (value : Int)
    (low : -(2^64) ≤ value) (high : value < 2^64) :
    wrapInt64 value = sectionInt64Spec value := by
  unfold wrapInt64 sectionInt64Spec
  split <;> (try split) <;> omega

/-- For signed inputs, a negative length wraps the guard threshold from
the positive end to the negative end. The chosen sum can wrap independently. -/
theorem newSectionReader_limit (reader : α) (offset length : Int)
    (offsetLow : -(2^63) ≤ offset) (offsetHigh : offset < 2^63)
    (lengthLow : -(2^63) ≤ length) (lengthHigh : length < 2^63) :
    (newSectionReader reader offset length).limit =
      if offset ≤ (if length < 0 then -(2^63) - 1 - length else 2^63 - 1 - length) then
        sectionInt64Spec (offset + length)
      else 2^63 - 1 := by
  have guard : wrapInt64 (2^63 - 1 - length) =
      if length < 0 then -(2^63) - 1 - length else 2^63 - 1 - length := by
    rw [wrapInt64_oneStep _ (by omega) (by omega)]
    unfold sectionInt64Spec
    split <;> (try split) <;> (try split) <;> omega
  simp only [newSectionReader, guard, wrapInt64_oneStep (offset + length) (by omega) (by omega)]

/-- On ordinary nonnegative offsets and lengths the effective limit is
the mathematical sum saturated at MaxInt64. -/
theorem newSectionReader_saturates (reader : α) (offset length : Int)
    (offsetLow : 0 ≤ offset) (offsetHigh : offset < 2^63)
    (lengthLow : 0 ≤ length) (lengthHigh : length < 2^63) :
    (newSectionReader reader offset length).limit = min (offset + length) (2^63 - 1) := by
  rw [newSectionReader_limit reader offset length (by omega) offsetHigh (by omega) lengthHigh]
  simp only [Int.not_lt.mpr lengthLow, ite_false]
  unfold sectionInt64Spec
  split <;> (try split) <;> (try split) <;> omega

/-- Go 1.27.0 io/io.go:559. Size refers to the established limit,
independent of the current cursor and original requested length. -/
def sectionReaderSize (state : SectionReaderState α) : Int :=
  wrapInt64 (state.limit - state.base)

theorem sectionReaderSize_cursor (state : SectionReaderState α) (cursor : Int) :
    sectionReaderSize { state with offset := cursor } = sectionReaderSize state := rfl

theorem sectionReaderSize_length (state : SectionReaderState α) (length : Int) :
    sectionReaderSize { state with length := length } = sectionReaderSize state := rfl

theorem sectionReaderSize_wrappingSubtraction (state : SectionReaderState α)
    (baseLow : -(2^63) ≤ state.base) (baseHigh : state.base < 2^63)
    (limitLow : -(2^63) ≤ state.limit) (limitHigh : state.limit < 2^63) :
    sectionReaderSize state = sectionInt64Spec (state.limit - state.base) := by
  unfold sectionReaderSize
  exact wrapInt64_oneStep _ (by omega) (by omega)

/-- Go 1.27.0 io/io.go:565–567. Outer exposes the original inputs,
not the capped size or the current cursor. -/
def sectionReaderOuter (state : SectionReaderState α) : α × Int × Int :=
  (state.reader, state.base, state.length)

theorem sectionReaderOuter_original (reader : α) (offset length cursor : Int) :
    sectionReaderOuter { newSectionReader reader offset length with offset := cursor } =
      (reader, offset, length) := rfl

/-- Go 1.27.0 io/io.go:524–540. Successful seeks can pass the section limit. -/
def sectionReaderSeek (state : SectionReaderState α) (delta whence : Int) :
    Except String (Int × Int) :=
  let seekFrom (origin : Int) :=
    let next := wrapInt64 (origin + delta)
    if next < state.base then .error "offset"
    else .ok (wrapInt64 (next - state.base), next)
  match whence with
  | 0 => seekFrom state.base
  | 1 => seekFrom state.offset
  | 2 => seekFrom state.limit
  | _ => .error "whence"

theorem sectionReaderSeek_start (state : SectionReaderState α) (delta : Int)
    (fits : ¬ wrapInt64 (state.base + delta) < state.base) :
    sectionReaderSeek state delta 0 =
      .ok (wrapInt64 (wrapInt64 (state.base + delta) - state.base), wrapInt64 (state.base + delta)) := by
  simp [sectionReaderSeek, fits]

theorem sectionReaderSeek_badWhence (state : SectionReaderState α) (delta whence : Int)
    (invalid : whence ≠ 0 ∧ whence ≠ 1 ∧ whence ≠ 2) :
    sectionReaderSeek state delta whence = .error "whence" := by
  unfold sectionReaderSeek
  split <;> simp_all

private theorem sectionReaderWrap_eq_int64 (value : Int) :
    wrapInt64 value = (Int64.ofInt value).toInt := by
  rw [Int64.toInt_ofInt]
  simp only [wrapInt64, Int.bmod, Int64.size]
  split <;> omega

/-- Select the origin before computing the wrapped cursor. Invalid whence
and positions below the base return an error without a new cursor. -/
theorem sectionReaderSeek_int64 (state : SectionReaderState α) (delta whence : Int) :
    sectionReaderSeek state delta whence =
      let origin :=
        if whence = 0 then some state.base
        else if whence = 1 then some state.offset
        else if whence = 2 then some state.limit
        else none
      match origin with
      | none => .error "whence"
      | some start =>
        let next := (Int64.ofInt (start + delta)).toInt
        if next < state.base then .error "offset"
        else .ok ((Int64.ofInt (next - state.base)).toInt, next) := by
  by_cases start : whence = 0
  · subst whence
    simp [sectionReaderSeek, sectionReaderWrap_eq_int64]
  by_cases current : whence = 1
  · subst whence
    simp [sectionReaderSeek, sectionReaderWrap_eq_int64]
  by_cases last : whence = 2
  · subst whence
    simp [sectionReaderSeek, sectionReaderWrap_eq_int64]
  simp [sectionReaderSeek_badWhence state delta whence ⟨start, current, last⟩,
    start, current, last]

/-- Go 1.27.0 io/io.go:542–556. The optional pair is the delegated
absolute offset and request length. The reader result is delegated. -/
def sectionReaderReadAt (state : SectionReaderState α) (relative : Int) (length : Nat)
    (read : Int → Nat → Nat × Option β) (eof : β) :
    Option (Int × Nat) × Nat × Option β :=
  if relative < 0 ∨ relative ≥ sectionReaderSize state then (none, 0, some eof)
  else
    let absolute := wrapInt64 (relative + state.base)
    let available := wrapInt64 (state.limit - absolute)
    let short := (length : Int) > available
    let request := if short then available.toNat else length
    let (n, failure) := read absolute request
    (some (absolute, request), n, if short && failure.isNone then some eof else failure)

theorem sectionReaderReadAt_outside (state : SectionReaderState α) (relative : Int)
    (length : Nat) (read : Int → Nat → Nat × Option β) (eof : β)
    (outside : relative < 0 ∨ relative ≥ sectionReaderSize state) :
    sectionReaderReadAt state relative length read eof = (none, 0, some eof) := by
  simp [sectionReaderReadAt, outside]

theorem sectionReaderReadAt_cursor (state : SectionReaderState α) (cursor relative : Int)
    (length : Nat) (read : Int → Nat → Nat × Option β) (eof : β) :
    sectionReaderReadAt { state with offset := cursor } relative length read eof =
      sectionReaderReadAt state relative length read eof := rfl

/-- Go 1.27.0 io/io.go:509–519. The reader supplies the delegated result.
The error constructor represents a negative slice bound after int64 wrapping. -/
def sectionReaderRead (state : SectionReaderState α) (length : Nat)
    (read : Int → Nat → Nat × Option β) (eof : β) :
    Except Unit (Option (Int × Nat) × Nat × Option β × Int) :=
  if state.offset ≥ state.limit then .ok (none, 0, some eof, state.offset)
  else
    let available := wrapInt64 (state.limit - state.offset)
    if available < 0 then .error ()
    else
      let request := min length available.toNat
      let (n, failure) := read state.offset request
      .ok (some (state.offset, request), n, failure, wrapInt64 (state.offset + n))

theorem sectionReaderRead_end (state : SectionReaderState α) (length : Nat)
    (read : Int → Nat → Nat × Option β) (eof : β) (ended : state.offset ≥ state.limit) :
    sectionReaderRead state length read eof = .ok (none, 0, some eof, state.offset) := by
  simp [sectionReaderRead, ended]

theorem sectionReaderRead_delegates (state : SectionReaderState α) (length : Nat)
    (read : Int → Nat → Nat × Option β) (eof : β)
    (within : state.offset < state.limit) (fits : 0 ≤ wrapInt64 (state.limit - state.offset)) :
    sectionReaderRead state length read eof =
      let request := min length (wrapInt64 (state.limit - state.offset)).toNat
      let (n, failure) := read state.offset request
      .ok (some (state.offset, request), n, failure, wrapInt64 (state.offset + n)) := by
  simp [sectionReaderRead, Int.not_le.mpr within, Int.not_lt.mpr fits]

private theorem wrapInt64_bounds (value : Int) :
    -(2^63) ≤ wrapInt64 value ∧ wrapInt64 value < 2^63 := by
  have lower := Int.emod_nonneg (value + 2^63) (by decide : (2^64 : Int) ≠ 0)
  have upper := Int.emod_lt_of_pos (value + 2^63) (by decide : (0 : Int) < 2^64)
  unfold wrapInt64
  omega

private theorem wrappedSectionRemaining (base limit relative : Int)
    (baseLow : -(2^63) ≤ base) (baseHigh : base < 2^63)
    (limitLow : -(2^63) ≤ limit) (limitHigh : limit < 2^63)
    (start : 0 ≤ relative) (within : relative < wrapInt64 (limit - base)) :
    wrapInt64 (limit - wrapInt64 (relative + base)) =
      wrapInt64 (limit - base) - relative := by
  have sizeBound := (wrapInt64_bounds (limit - base)).2
  have absoluteBound := wrapInt64_bounds (relative + base)
  rw [wrapInt64_oneStep (limit - wrapInt64 (relative + base)) (by omega) (by omega)]
  rw [wrapInt64_oneStep (relative + base) (by omega) (by omega)]
  rw [wrapInt64_oneStep (limit - base) (by omega) (by omega)] at within ⊢
  simp only [sectionInt64Spec] at within ⊢
  split at within <;> (try split at within) <;> repeat' first | omega | split

/-- After a valid relative offset, the remaining length is the section size
minus that offset, even when the absolute address crosses the signed boundary.
Only a capped successful callback is converted to EOF. -/
theorem sectionReaderReadAt_result (state : SectionReaderState α) (relative : Int)
    (length : Nat) (read : Int → Nat → Nat × Option β) (eof : β)
    (baseLow : -(2^63) ≤ state.base) (baseHigh : state.base < 2^63)
    (limitLow : -(2^63) ≤ state.limit) (limitHigh : state.limit < 2^63) :
    sectionReaderReadAt state relative length read eof =
      let size := sectionInt64Spec (state.limit - state.base)
      if 0 ≤ relative ∧ relative < size then
        let absolute := sectionInt64Spec (state.base + relative)
        let request := min length (size - relative).toNat
        let (n, failure) := read absolute request
        (some (absolute, request), n,
          if request < length then some (failure.getD eof) else failure)
      else (none, 0, some eof) := by
  have sizeEq := sectionReaderSize_wrappingSubtraction state baseLow baseHigh limitLow limitHigh
  have sizeBound := (wrapInt64_bounds (state.limit - state.base)).2
  unfold sectionReaderReadAt
  by_cases inside : 0 ≤ relative ∧ relative < sectionInt64Spec (state.limit - state.base)
  · have guard : ¬ (relative < 0 ∨ relative ≥ sectionReaderSize state) := by
      rw [sizeEq]
      omega
    have inWrapped : relative < wrapInt64 (state.limit - state.base) := by
      rw [← sizeEq] at inside
      exact inside.2
    have available := wrappedSectionRemaining state.base state.limit relative
      baseLow baseHigh limitLow limitHigh inside.1 inWrapped
    have absolute : wrapInt64 (relative + state.base) =
        sectionInt64Spec (state.base + relative) := by
      rw [Int.add_comm relative state.base, wrapInt64_oneStep _ (by omega) (by omega)]
    rw [ite_eq_right guard, ite_eq_left inside]
    change wrapInt64 (state.limit - state.base) =
      sectionInt64Spec (state.limit - state.base) at sizeEq
    dsimp only
    rw [available, sizeEq, absolute]
    by_cases cap : (length : Int) > sectionInt64Spec (state.limit - state.base) - relative
    · have clipped : (sectionInt64Spec (state.limit - state.base) - relative).toNat < length := by omega
      simp only [cap, ite_true, Nat.min_eq_right (Nat.le_of_lt clipped), clipped]
      cases read (sectionInt64Spec (state.base + relative))
        (sectionInt64Spec (state.limit - state.base) - relative).toNat with
      | mk n failure => cases failure <;> rfl
    · have fits : length ≤ (sectionInt64Spec (state.limit - state.base) - relative).toNat := by omega
      simp [cap, Nat.min_eq_left fits]
  · have guard : relative < 0 ∨ relative ≥ sectionReaderSize state := by rw [sizeEq]; omega
    simp [inside, guard]

/-- At the end no callback occurs. Before the end, a mathematical span of
at least 2^63 becomes a negative Go slice bound. Otherwise the callback is
capped to the remaining bytes, so a compliant count advances the cursor
without exceeding the limit or wrapping. -/
theorem sectionReaderRead_result (state : SectionReaderState α) (length : Nat)
    (read : Int → Nat → Nat × Option β) (eof : β)
    (offsetLow : -(2^63) ≤ state.offset) (offsetHigh : state.offset < 2^63)
    (limitLow : -(2^63) ≤ state.limit) (limitHigh : state.limit < 2^63)
    (compliant : ∀ offset len, (read offset len).1 ≤ len) :
    sectionReaderRead state length read eof =
      if state.limit ≤ state.offset then .ok (none, 0, some eof, state.offset)
      else
        let span := state.limit - state.offset
        if 2^63 ≤ span then .error ()
        else
          let request := min length span.toNat
          let (n, failure) := read state.offset request
          .ok (some (state.offset, request), n, failure, state.offset + n) := by
  by_cases ended : state.limit ≤ state.offset
  · simp [sectionReaderRead, ended]
  · let span := state.limit - state.offset
    have positive : 0 < span := by dsimp [span]; omega
    have bounded : span < 2^64 := by dsimp [span]; omega
    have available : wrapInt64 (state.limit - state.offset) = sectionInt64Spec span :=
      wrapInt64_oneStep span (by omega) bounded
    change sectionReaderRead state length read eof =
      (if state.limit ≤ state.offset then .ok (none, 0, some eof, state.offset)
       else if 2^63 ≤ span then .error ()
       else let request := min length span.toNat
            let (n, failure) := read state.offset request
            .ok (some (state.offset, request), n, failure, state.offset + n))
    by_cases overflow : 2^63 ≤ span
    · have wrapped : sectionInt64Spec span = span - 2^64 := by
        unfold sectionInt64Spec
        rw [ite_eq_right (by omega), ite_eq_left overflow]
      have negative : span - 2^64 < 0 := by omega
      simp only [sectionReaderRead, ended, available, wrapped, negative, overflow, ite_true, ite_false]
    · have wrapped : sectionInt64Spec span = span := by
        unfold sectionInt64Spec
        rw [ite_eq_right (by omega), ite_eq_right overflow]
      have nonnegative : ¬ span < 0 := by omega
      simp only [sectionReaderRead, ended, available, wrapped, nonnegative, overflow, ite_false]
      have count := compliant state.offset (min length span.toNat)
      cases hresult : read state.offset (min length span.toNat) with
      | mk n failure =>
        rw [hresult] at count
        have requestBound : min length span.toNat ≤ span.toNat := Nat.min_le_right _ _
        have advance : (n : Int) ≤ span := by omega
        have cursorLow : -(2^63) ≤ state.offset + (n : Int) := by omega
        have cursorHigh : state.offset + (n : Int) < 2^63 := by
          dsimp [span] at advance
          omega
        have cursor : wrapInt64 (state.offset + n) = state.offset + n := by
          rw [wrapInt64_oneStep _ (by omega) (by omega)]
          unfold sectionInt64Spec
          rw [ite_eq_right (by omega), ite_eq_right (by omega)]
        simp [cursor]

end GoLean.IO
