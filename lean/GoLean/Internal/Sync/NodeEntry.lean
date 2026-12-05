namespace GoLean.Internal.Sync

inductive NodeHeader (α : Type) where
  | entry (identity : α)
  | indirect (identity : α)

inductive NodeConversionFault where
  | nilReceiver
  | wrongKind

/-- Go 1.27.0 internal/sync/hashtriemap.go:706–711. -/
def nodeEntry : Option (NodeHeader α) → Except NodeConversionFault α
  | none => .error .nilReceiver
  | some (.indirect _) => .error .wrongKind
  | some (.entry id) => .ok id

theorem nodeEntry_identity (id : α) : nodeEntry (some (.entry id)) = .ok id := rfl
theorem nodeEntry_wrongKind (id : α) : nodeEntry (some (.indirect id)) = .error .wrongKind := rfl
theorem nodeEntry_nil : nodeEntry (α := α) none = .error .nilReceiver := rfl

/-- Go 1.27.0 internal/sync/hashtriemap.go:713–718. -/
def nodeIndirect : Option (NodeHeader α) → Except NodeConversionFault α
  | none => .error .nilReceiver
  | some (.entry _) => .error .wrongKind
  | some (.indirect id) => .ok id

theorem nodeIndirect_identity (id : α) : nodeIndirect (some (.indirect id)) = .ok id := rfl
theorem nodeIndirect_wrongKind (id : α) : nodeIndirect (some (.entry id)) = .error .wrongKind := rfl
theorem nodeIndirect_nil : nodeIndirect (α := α) none = .error .nilReceiver := rfl

end GoLean.Internal.Sync
