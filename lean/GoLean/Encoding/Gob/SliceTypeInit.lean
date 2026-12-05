namespace GoLean.Encoding.Gob

structure SliceInitDescriptor where
  name : String
  typeId : Nat
  elementId : Nat

inductive SliceInitElement where
  | self
  | other (typeId : Nat)

/-- Go 1.27.0 encoding/gob/type.go:390–399. Register the receiver before
reading the element ID, and register a distinct unassigned element afterward.
The result includes the number of descriptors appended to the registry. -/
def sliceTypeInit (s : SliceInitDescriptor) (next : Nat) (element : SliceInitElement) :
    SliceInitDescriptor × Nat :=
  let fresh := s.typeId == 0
  let assigned := if fresh then next else s.typeId
  let receiverCount := if fresh then 1 else 0
  match element with
  | .self => ({ s with typeId := assigned, elementId := assigned }, receiverCount)
  | .other id =>
    if id = 0 then
      ({ s with typeId := assigned, elementId := next + receiverCount }, receiverCount + 1)
    else ({ s with typeId := assigned, elementId := id }, receiverCount)

theorem sliceTypeInit_self (s : SliceInitDescriptor) (next : Nat) :
    sliceTypeInit s next .self =
      if s.typeId = 0 then (⟨s.name, next, next⟩, 1)
      else (⟨s.name, s.typeId, s.typeId⟩, 0) := by
  by_cases fresh : s.typeId = 0 <;> simp [sliceTypeInit, fresh]

theorem sliceTypeInit_registeredElement (s : SliceInitDescriptor) (next id : Nat) (known : id ≠ 0) :
    sliceTypeInit s next (.other id) =
      if s.typeId = 0 then (⟨s.name, next, id⟩, 1)
      else (⟨s.name, s.typeId, id⟩, 0) := by
  by_cases fresh : s.typeId = 0 <;> simp [sliceTypeInit, fresh, known]

theorem sliceTypeInit_freshElement (s : SliceInitDescriptor) (next : Nat) :
    sliceTypeInit s next (.other 0) =
      if s.typeId = 0 then (⟨s.name, next, next + 1⟩, 2)
      else (⟨s.name, s.typeId, next⟩, 1) := by
  by_cases fresh : s.typeId = 0 <;> simp [sliceTypeInit, fresh]

end GoLean.Encoding.Gob
