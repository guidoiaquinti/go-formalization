import Init.Data.BitVec.Lemmas
import Init.Data.List.Nat.TakeDrop

namespace GoLean.Index.Suffixarray

structure View (α : Type) where
  backing : Option (List α)
  length : Nat

structure Ints where
  words32 : View (BitVec 32)
  words64 : View (BitVec 64)

structure IndexState where
  data : View (BitVec 8)
  sa : Ints

inductive AccessFailure where
  | nilReceiver
  | bounds

private def nilView : View α := ⟨none, 0⟩

private def selectIndex (v : View α) (i : Int) : Except AccessFailure α :=
  if i < 0 || v.length ≤ i.toNat then .error .bounds
  else match (v.backing.getD [])[i.toNat]? with
    | none => .error .bounds
    | some value => .ok value

private def replaceIndex (v : View α) (i : Int) (value : α) : Except AccessFailure (View α) :=
  (selectIndex v i).map fun _ => { v with backing := v.backing.map (·.set i.toNat value) }

private def subview (v : View α) (i j : Int) : Except AccessFailure (View α) :=
  if i < 0 || j < i || (v.backing.getD []).length < j.toNat then .error .bounds
  else .ok ⟨v.backing.map (·.drop i.toNat), (j - i).toNat⟩

/-- Go 1.27.0 src/index/suffixarray/suffixarray.go:48–50. Both lengths contribute. -/
def intsLen (s : Option Ints) : Except AccessFailure Nat :=
  match s with
  | none => .error .nilReceiver
  | some s => .ok (s.words32.length + s.words64.length)

/-- Go 1.27.0 suffixarray.go:52–57. Selection is by nilness, with signed
    widening for the 32-bit representation. -/
def intsGet (s : Option Ints) (i : Int) : Except AccessFailure Int :=
  match s with
  | none => .error .nilReceiver
  | some s =>
    if s.words32.backing.isSome then (selectIndex s.words32 i).map BitVec.toInt
    else (selectIndex s.words64 i).map BitVec.toInt

/-- Go 1.27.0 suffixarray.go:59–65. A successful write changes only one
    cell; conversion to int32 preserves the low word. -/
def intsSet (s : Option Ints) (i value : Int) : Except AccessFailure Ints :=
  match s with
  | none => .error .nilReceiver
  | some s =>
    if s.words32.backing.isSome then
      (replaceIndex s.words32 i (BitVec.ofInt 32 value)).map fun v => {s with words32 := v}
    else (replaceIndex s.words64 i (BitVec.ofInt 64 value)).map fun v => {s with words64 := v}

/-- Go 1.27.0 suffixarray.go:67–72. The selected view can extend through
    capacity, and the returned capacity shrinks by the starting offset. -/
def intsSlice (s : Option Ints) (i j : Int) : Except AccessFailure Ints :=
  match s with
  | none => .error .nilReceiver
  | some s =>
    if s.words32.backing.isSome then
      (subview s.words32 i j).map fun v => ⟨v, nilView⟩
    else (subview s.words64 i j).map fun v => ⟨nilView, v⟩

/-- Go 1.27.0 suffixarray.go:241–243. Return the original data view. -/
def indexBytes (s : Option IndexState) : Except AccessFailure (View (BitVec 8)) :=
  match s with
  | none => .error .nilReceiver
  | some s => .ok s.data

/-- Go 1.27.0 suffixarray.go:245–247. Read the suffix offset and slice
    through the visible end, retaining spare capacity. -/
def indexAt (s : Option IndexState) (i : Int) : Except AccessFailure (View (BitVec 8)) := do
  let .some s := s | throw .nilReceiver
  let start ← intsGet (some s.sa) i
  subview s.data start (Int.ofNat s.data.length)

/-- The modeled backing contains the accessible capacity, including spare cells. -/
def View.capacity (v : View α) : Nat := (v.backing.getD []).length

/-- Dropping the low index retains the remaining storage, including spare
cells. Concrete pointer identity is checked by the Go overlay. -/
theorem View.drop_capacity (v : View α) (offset length : Nat) :
    let tail : View α := ⟨v.backing.map (·.drop offset), length⟩
    tail.capacity = v.capacity - offset ∧ tail.backing.isSome = v.backing.isSome := by
  cases v with
  | mk backing visible => cases backing <;> simp [View.capacity]

private theorem selectIndex_read (v : View α) (i : Int)
    (legal : v.length ≤ v.capacity) (nonnegative : 0 ≤ i) (within : i.toNat < v.length) :
    selectIndex v i = .ok ((v.backing.getD [])[i.toNat]'(Nat.lt_of_lt_of_le within legal)) := by
  simp [selectIndex, Int.not_lt.mpr nonnegative, Nat.not_le.mpr within,
    List.getElem?_eq_getElem (Nat.lt_of_lt_of_le within legal)] <;> rfl

private theorem selectIndex_bounds (v : View α) (i : Int)
    (bad : i < 0 ∨ v.length ≤ i.toNat) :
    selectIndex v i = .error .bounds := by
  rcases bad with bad | bad <;> simp [selectIndex, bad]

theorem intsGet_nil (i : Int) : intsGet none i = .error .nilReceiver := rfl

theorem intsGet_read32 (s : Ints) (i : Int)
    (selected : s.words32.backing.isSome = true)
    (legal : s.words32.length ≤ s.words32.capacity)
    (nonnegative : 0 ≤ i) (within : i.toNat < s.words32.length) :
    intsGet (some s) i =
      .ok ((s.words32.backing.getD [])[i.toNat]'(Nat.lt_of_lt_of_le within legal)).toInt := by
  simp [intsGet, selected, Except.map, selectIndex_read _ _ legal nonnegative within]

theorem intsGet_read64 (s : Ints) (i : Int)
    (selected : s.words32.backing.isSome = false)
    (legal : s.words64.length ≤ s.words64.capacity)
    (nonnegative : 0 ≤ i) (within : i.toNat < s.words64.length) :
    intsGet (some s) i =
      .ok ((s.words64.backing.getD [])[i.toNat]'(Nat.lt_of_lt_of_le within legal)).toInt := by
  simp [intsGet, selected, Except.map, selectIndex_read _ _ legal nonnegative within]

private def selectedLength (s : Ints) : Nat :=
  if s.words32.backing.isSome then s.words32.length else s.words64.length

theorem intsGet_bounds (s : Ints) (i : Int)
    (bad : i < 0 ∨ selectedLength s ≤ i.toNat) :
    intsGet (some s) i = .error .bounds := by
  cases h : s.words32.backing.isSome <;>
    simp_all [intsGet, selectedLength, Except.map, selectIndex_bounds]

private theorem replaceIndex_cells (v : View α) (i : Int) (value : α)
    (legal : v.length ≤ v.capacity) (nonnegative : 0 ≤ i) (within : i.toNat < v.length) :
    ∃ r : View α, replaceIndex v i value = .ok r ∧
      r.length = v.length ∧ r.capacity = v.capacity ∧
      r.backing.isSome = v.backing.isSome ∧
      ∀ k : Nat, (r.backing.getD [])[k]? =
        if i.toNat = k then some value else (v.backing.getD [])[k]? := by
  have room := Nat.lt_of_lt_of_le within legal
  refine ⟨{v with backing := v.backing.map (·.set i.toNat value)}, ?_, rfl, ?_, ?_, ?_⟩
  · simp [replaceIndex, Except.map, selectIndex_read _ _ legal nonnegative within]
  · cases v with
    | mk backing length => cases backing <;> simp [View.capacity]
  · simp
  · intro k
    cases v with
    | mk backing length =>
      cases backing with
      | none => simp [View.capacity] at room
      | some cells =>
        have fits : i.toNat < cells.length := room
        simp [List.getElem?_set, fits]

theorem intsSet_nil (i value : Int) : intsSet none i value = .error .nilReceiver := rfl

theorem intsSet_write32 (s : Ints) (i value : Int)
    (selected : s.words32.backing.isSome = true)
    (legal : s.words32.length ≤ s.words32.capacity)
    (nonnegative : 0 ≤ i) (within : i.toNat < s.words32.length) :
    ∃ r : View (BitVec 32), intsSet (some s) i value = .ok {s with words32 := r} ∧
      r.length = s.words32.length ∧ r.capacity = s.words32.capacity ∧
      r.backing.isSome = s.words32.backing.isSome ∧
      ∀ k : Nat, (r.backing.getD [])[k]? =
        if i.toNat = k then some (BitVec.ofInt 32 value) else (s.words32.backing.getD [])[k]? := by
  obtain ⟨r, write, facts⟩ := replaceIndex_cells _ _ (BitVec.ofInt 32 value) legal nonnegative within
  exact ⟨r, by simp [intsSet, selected, write, Except.map], facts⟩

theorem intsSet_write64 (s : Ints) (i value : Int)
    (selected : s.words32.backing.isSome = false)
    (legal : s.words64.length ≤ s.words64.capacity)
    (nonnegative : 0 ≤ i) (within : i.toNat < s.words64.length) :
    ∃ r : View (BitVec 64), intsSet (some s) i value = .ok {s with words64 := r} ∧
      r.length = s.words64.length ∧ r.capacity = s.words64.capacity ∧
      r.backing.isSome = s.words64.backing.isSome ∧
      ∀ k : Nat, (r.backing.getD [])[k]? =
        if i.toNat = k then some (BitVec.ofInt 64 value) else (s.words64.backing.getD [])[k]? := by
  obtain ⟨r, write, facts⟩ := replaceIndex_cells _ _ (BitVec.ofInt 64 value) legal nonnegative within
  exact ⟨r, by simp [intsSet, selected, write, Except.map], facts⟩

theorem intsSet_bounds (s : Ints) (i value : Int)
    (bad : i < 0 ∨ selectedLength s ≤ i.toNat) :
    intsSet (some s) i value = .error .bounds := by
  cases h : s.words32.backing.isSome <;>
    simp_all [intsSet, selectedLength, replaceIndex, Except.map, selectIndex_bounds]

private theorem subview_spec (v : View α) (i j : Int) :
    subview v i j =
      if i < 0 ∨ j < i ∨ v.capacity < j.toNat then .error .bounds
      else .ok ⟨v.backing.map (·.drop i.toNat), j.toNat - i.toNat⟩ := by
  by_cases bad : i < 0 ∨ j < i ∨ v.capacity < j.toNat
  · simp [View.capacity] at bad
    simp [subview, View.capacity, or_assoc, bad]
  · have length : (j - i).toNat = j.toNat - i.toNat := by omega
    simp [View.capacity] at bad
    simp [subview, View.capacity, or_assoc, length]

theorem intsSlice_nil (i j : Int) : intsSlice none i j = .error .nilReceiver := rfl

theorem intsSlice_view32 (s : Ints) (i j : Int)
    (selected : s.words32.backing.isSome = true) :
    intsSlice (some s) i j =
      if i < 0 ∨ j < i ∨ s.words32.capacity < j.toNat then .error .bounds
      else .ok ⟨⟨s.words32.backing.map (·.drop i.toNat), j.toNat - i.toNat⟩, nilView⟩ := by
  simp only [intsSlice, selected, ↓reduceIte, subview_spec]
  split <;> rfl

theorem intsSlice_view64 (s : Ints) (i j : Int)
    (selected : s.words32.backing.isSome = false) :
    intsSlice (some s) i j =
      if i < 0 ∨ j < i ∨ s.words64.capacity < j.toNat then .error .bounds
      else .ok ⟨nilView, ⟨s.words64.backing.map (·.drop i.toNat), j.toNat - i.toNat⟩⟩ := by
  simp only [intsSlice, selected, Bool.false_eq_true, ↓reduceIte, subview_spec]
  split <;> rfl

theorem indexAt_nil (i : Int) : indexAt none i = .error .nilReceiver := rfl

theorem indexAt_suffix (s : IndexState) (i : Int) (legal : s.data.length ≤ s.data.capacity) :
    indexAt (some s) i =
      match intsGet (some s.sa) i with
      | .error reason => .error reason
      | .ok start =>
        if start < 0 ∨ s.data.length < start.toNat then .error .bounds
        else .ok ⟨s.data.backing.map (·.drop start.toNat), s.data.length - start.toNat⟩ := by
  unfold indexAt
  cases h : intsGet (some s.sa) i with
  | error reason => simp only [h]; rfl
  | ok start =>
    simp only [h]
    change subview s.data start (Int.ofNat s.data.length) = _
    simp [subview_spec, Nat.not_lt.mpr legal]

theorem intsLen_sum (a : Ints) :
    intsLen (some a) = .ok (a.words32.length + a.words64.length) := rfl

theorem intsGet_negative :
    intsGet (some ⟨⟨some [0xffffffff], 1⟩, ⟨some [2], 1⟩⟩) 0 = .ok (-1) := rfl

theorem intsSet_truncates :
    intsSet (some ⟨⟨some [8, 9], 1⟩, nilView⟩) 0 4294967297 =
      .ok ⟨⟨some [1, 9], 1⟩, nilView⟩ := rfl

theorem intsSlice_spare :
    intsSlice (some ⟨⟨some [8, 9], 1⟩, nilView⟩) 1 2 =
      .ok ⟨⟨some [9], 1⟩, nilView⟩ := rfl

theorem indexBytes_original (s : IndexState) : indexBytes (some s) = .ok s.data := rfl

theorem indexAt_spare :
    indexAt (some ⟨⟨some [6, 7, 8], 2⟩, ⟨⟨some [1], 1⟩, nilView⟩⟩) 0 =
      .ok ⟨some [7, 8], 1⟩ := rfl

end GoLean.Index.Suffixarray
