namespace GoLean.Runtime.RawAllocation

/-- Observable metadata for two views of the newly allocated or borrowed bytes. -/
structure StringViews where
  stringLength : Nat
  sliceLength : Nat
  sliceCapacity : Nat
  shared : Bool
  scratch : Bool

/-- Go 1.27.0 runtime/string.go:321–328. Storage contents are uninitialized. -/
def rawstring (size : Nat) : StringViews :=
  ⟨size, size, size, size != 0, false⟩

theorem rawstring_views (size : Nat) :
    (rawstring size).stringLength = size ∧ (rawstring size).sliceCapacity = size ∧
    (rawstring size).shared = (size != 0) := by simp [rawstring]

/-- Go 1.27.0 runtime/string.go:185–193. Nonempty scratch requests only. -/
def rawstringtmp (scratch : Bool) (size : Nat) : StringViews :=
  if scratch && size ≤ 32 then ⟨size, size, 32, true, true⟩ else rawstring size

theorem rawstringtmp_scratch (size : Nat) (_positive : 0 < size) (h : size ≤ 32) :
    (rawstringtmp true size).sliceCapacity = 32 ∧ (rawstringtmp true size).scratch = true := by
  simp [rawstringtmp, h]

theorem rawstringtmp_large (size : Nat) (h : 32 < size) :
    (rawstringtmp true size).sliceCapacity = size ∧ (rawstringtmp true size).scratch = false := by
  simp [rawstringtmp, rawstring, Nat.not_le.mpr h]

structure SliceAllocation where
  length : Nat
  capacity : Nat
  clearedBytes : Nat

/-- Go 1.27.0 runtime/string.go:331–340. The allocator supplies rounded bytes. -/
def rawbyteslice (size rounded : Nat) : SliceAllocation :=
  ⟨size, rounded, rounded - size⟩

theorem rawbyteslice_tail (size rounded : Nat) (h : size ≤ rounded) :
    (rawbyteslice size rounded).length + (rawbyteslice size rounded).clearedBytes =
      (rawbyteslice size rounded).capacity := by
  exact Nat.add_sub_of_le h

/-- Go 1.27.0 runtime/string.go:343–355. The allocator supplies rounded bytes. -/
def rawruneslice (size rounded : Nat) : SliceAllocation :=
  ⟨size, rounded / 4, rounded - size * 4⟩

theorem rawruneslice_tail (size cap : Nat) :
    (rawruneslice size (cap * 4)).capacity = cap ∧
    (rawruneslice size (cap * 4)).clearedBytes = (cap - size) * 4 := by
  simp [rawruneslice, Nat.sub_mul]

/-- Go 1.27.0 runtime/string.go:302–304. A cast preserves header identity. -/
def stringStructOf (header : Option (Nat × Nat)) : Option (Nat × Nat) := header

theorem stringStructOf_identity (header : Option (Nat × Nat)) :
    stringStructOf header = header := rfl

end GoLean.Runtime.RawAllocation
