namespace GoLean.Encoding.Gob

structure MapInitDescriptor where
  name : String
  typeId : Nat
  keyId : Nat
  elementId : Nat

inductive MapInitChild where
  | self
  | other (typeId : Nat)

private def readMapChild (receiver : Nat) : MapInitChild → Nat
  | .self => receiver
  | .other typeId => typeId

/-- Go 1.27.0 encoding/gob/type.go:360–365. Register the receiver before
copying the key and element IDs. The Boolean records a registry append. -/
def mapTypeInit (m : MapInitDescriptor) (next : Nat) (key element : MapInitChild) :
    MapInitDescriptor × Bool :=
  let fresh := m.typeId == 0
  let assigned := if fresh then next else m.typeId
  (⟨m.name, assigned, readMapChild assigned key, readMapChild assigned element⟩, fresh)

theorem mapTypeInit_fresh (m : MapInitDescriptor) (next : Nat)
    (key element : MapInitChild) (unassigned : m.typeId = 0) :
    mapTypeInit m next key element =
      (⟨m.name, next, (match key with | .self => next | .other id => id),
        (match element with | .self => next | .other id => id)⟩, true) := by
  cases key <;> cases element <;> simp [mapTypeInit, readMapChild, unassigned]

theorem mapTypeInit_registered (m : MapInitDescriptor) (next : Nat)
    (key element : MapInitChild) (registered : m.typeId ≠ 0) :
    mapTypeInit m next key element =
      (⟨m.name, m.typeId, (match key with | .self => m.typeId | .other id => id),
        (match element with | .self => m.typeId | .other id => id)⟩, false) := by
  cases key <;> cases element <;> simp [mapTypeInit, readMapChild, registered]

end GoLean.Encoding.Gob
