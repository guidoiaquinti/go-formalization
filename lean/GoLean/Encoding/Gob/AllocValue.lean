namespace GoLean.Encoding.Gob

structure AllocType where
  identity : Nat
  nonzeroSize : Bool

structure AllocValueView where
  typ : Nat
  zero : Bool
  addressable : Bool
  settable : Bool
  interfaceable : Bool
  storage : Option Nat

/-- Go 1.27.0 encoding/gob/decode.go:1316–1318. Reflect.New creates
    zeroed storage and Elem yields an addressable writable value.
    Storage identity is projected only for nonzero-size allocations. -/
def gobAllocValue (typ : Option AllocType) (next : Nat) :
    Option AllocValueView × Nat :=
  match typ with
  | none => (none, next)
  | some t =>
    let storage := if t.nonzeroSize then some next else none
    (some ⟨t.identity, true, true, true, true, storage⟩,
      if t.nonzeroSize then next + 1 else next)

theorem gobAllocValue_shape (typ : AllocType) (next : Nat) :
    (gobAllocValue (some typ) next).1 =
      some ⟨typ.identity, true, true, true, true, if typ.nonzeroSize then some next else none⟩ :=
  rfl

theorem gobAllocValue_distinct (identity next : Nat) :
    let typ := some (⟨identity, true⟩ : AllocType)
    let (first, next') := gobAllocValue typ next
    let (second, _) := gobAllocValue typ next'
    first.bind AllocValueView.storage ≠ second.bind AllocValueView.storage := by
  simp [gobAllocValue]

theorem gobAllocValue_nil (next : Nat) : gobAllocValue none next = (none, next) := rfl

end GoLean.Encoding.Gob
