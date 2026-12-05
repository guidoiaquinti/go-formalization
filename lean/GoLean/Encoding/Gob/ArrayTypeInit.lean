namespace GoLean.Encoding.Gob

structure ArrayInitDescriptor where
  name : String
  typeId : Nat
  elementId : Nat
  length : Nat

inductive ArrayInitElement where
  | self
  | registered (typeId : Nat)

/-- Go 1.27.0 encoding/gob/type.go:314–319. Allocate an ID only when the
descriptor is unregistered, then observe the element ID. The Boolean records
whether the descriptor was appended to the registry. -/
def arrayTypeInit (a : ArrayInitDescriptor) (next length : Nat) (element : ArrayInitElement) :
    ArrayInitDescriptor × Bool :=
  let fresh := a.typeId == 0
  let assigned := if fresh then next else a.typeId
  let elementId := match element with
    | .self => assigned
    | .registered id => id
  ({ a with typeId := assigned, elementId, length }, fresh)

theorem arrayTypeInit_fresh (a : ArrayInitDescriptor) (next length id : Nat) (fresh : a.typeId = 0) :
    arrayTypeInit a next length (.registered id) = (⟨a.name, next, id, length⟩, true) := by
  simp [arrayTypeInit, fresh]

theorem arrayTypeInit_registered (a : ArrayInitDescriptor) (next length id : Nat)
    (registered : a.typeId ≠ 0) :
    arrayTypeInit a next length (.registered id) = (⟨a.name, a.typeId, id, length⟩, false) := by
  simp [arrayTypeInit, registered]

theorem arrayTypeInit_self (a : ArrayInitDescriptor) (next length : Nat) :
    arrayTypeInit a next length .self =
      if a.typeId = 0 then (⟨a.name, next, next, length⟩, true)
      else (⟨a.name, a.typeId, a.typeId, length⟩, false) := by
  by_cases fresh : a.typeId = 0 <;> simp [arrayTypeInit, fresh]

end GoLean.Encoding.Gob
