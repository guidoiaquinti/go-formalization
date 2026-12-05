import Init.Data.Array.Lemmas

namespace GoLean.Go.Doc

private abbrev Key := List Nat
private abbrev InterfaceID := Option Nat

structure RememberSlice where
  allocation : Nat
  offset : Nat
  length : Nat
  capacity : Nat

abbrev RememberMap := Key → Option (Option RememberSlice)
abbrev RememberHeap := Nat → Array InterfaceID

structure RememberState where
  fixmap : Option RememberMap
  heap : RememberHeap
  fresh : Nat

private def maps (state : RememberState) : RememberMap :=
  state.fixmap.getD (fun _ => none)

private def storedSlice (state : RememberState) (key : Key) : Option RememberSlice :=
  (maps state key).join

private def visible (state : RememberState) (slice : RememberSlice) : List InterfaceID :=
  ((state.heap slice.allocation).toList.drop slice.offset).take slice.length

private def install (state : RememberState) (key : Key) (slice : RememberSlice)
    (heap : RememberHeap) (fresh : Nat) : RememberState :=
  ⟨some (fun k => if k = key then some (some slice) else maps state k), heap, fresh⟩

private def allocate (state : RememberState) (key : Key) (old : Option RememberSlice)
    (typ : InterfaceID) (grownCapacity : Nat) : RememberState :=
  let appended := (old.map (visible state)).getD [] ++ [typ]
  let storage := (appended ++ List.replicate (grownCapacity - appended.length) none).toArray
  let heap := fun allocation => if allocation = state.fresh then storage else state.heap allocation
  install state key ⟨state.fresh, 0, appended.length, grownCapacity⟩ heap (state.fresh + 1)

/-- Go 1.27.0, src/go/doc/reader.go:255–260. Maps project to exact byte
    keys and slice views. When append reuses an allocation, other views
    can see the write. Growth takes the capacity supplied by the
    delegated append runtime and an unused allocation identity. -/
def remember (state : Option RememberState) (key : Key) (typ : InterfaceID)
    (grownCapacity : Nat) : Except Unit RememberState :=
  match state with
  | none => .error ()
  | some state =>
    match storedSlice state key with
    | none => .ok (allocate state key none typ grownCapacity)
    | some old =>
      if old.length < old.capacity then
        let heap := fun allocation => if allocation = old.allocation then
          (state.heap allocation).set! (old.offset + old.length) typ
          else state.heap allocation
        .ok (install state key { old with length := old.length + 1 } heap state.fresh)
      else .ok (allocate state key (some old) typ grownCapacity)

theorem remember_nil (key : Key) (typ : InterfaceID) (capacity : Nat) :
    remember none key typ capacity = .error () := rfl

theorem remember_nilMap (state : RememberState) (key : Key) (typ : InterfaceID)
    (capacity : Nat) (empty : state.fixmap = none) :
    remember (some state) key typ capacity =
      .ok ⟨some (fun name => if name = key then some (some ⟨state.fresh, 0, 1, capacity⟩) else none),
        (fun allocation => if allocation = state.fresh then
          (typ :: List.replicate (capacity - 1) none).toArray else state.heap allocation),
        state.fresh + 1⟩ := by
  simp [remember, storedSlice, maps, empty, install, allocate]

theorem remember_otherKeys (state result : RememberState) (key other : Key) (typ : InterfaceID)
    (capacity : Nat) (different : other ≠ key)
    (success : remember (some state) key typ capacity = .ok result) :
    maps result other = maps state other := by
  cases present : storedSlice state key with
  | none =>
    simp only [remember, present, Except.ok.injEq] at success
    rw [← success]
    simp [allocate, install, maps, different]
  | some old =>
    by_cases spare : old.length < old.capacity
    · simp only [remember, present, ite_eq_left spare, Except.ok.injEq] at success
      rw [← success]
      simp [install, maps, different]
    · simp only [remember, present, ite_eq_right spare, Except.ok.injEq] at success
      rw [← success]
      simp [allocate, install, maps, different]

theorem remember_reusesBacking (state : RememberState) (key : Key) (typ : InterfaceID)
    (capacity : Nat) (old : RememberSlice) (present : storedSlice state key = some old)
    (spare : old.length < old.capacity) :
    remember (some state) key typ capacity =
      .ok ⟨some (fun name => if name = key then some (some {old with length := old.length + 1})
          else maps state name),
        (fun allocation => if allocation = old.allocation then
          (state.heap allocation).set! (old.offset + old.length) typ else state.heap allocation),
        state.fresh⟩ := by
  simp [remember, present, spare, install]

theorem remember_growsBacking (state : RememberState) (key : Key) (typ : InterfaceID)
    (capacity : Nat) (old : RememberSlice) (present : storedSlice state key = some old)
    (full : old.capacity ≤ old.length) :
    remember (some state) key typ capacity =
      let appended := visible state old ++ [typ]
      .ok ⟨some (fun name => if name = key then
          some (some ⟨state.fresh, 0, appended.length, capacity⟩) else maps state name),
        (fun allocation => if allocation = state.fresh then
          (appended ++ List.replicate (capacity - appended.length) none).toArray else state.heap allocation),
        state.fresh + 1⟩ := by
  simp [remember, present, Nat.not_lt.mpr full, install, allocate]

end GoLean.Go.Doc
