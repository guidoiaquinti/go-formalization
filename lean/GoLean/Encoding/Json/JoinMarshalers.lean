namespace GoLean.Encoding.Json

structure MarshalerList (α : Type) where
  callbacks : List α
  fromAny : Bool

/-- Go 1.27.0 encoding/json/v2/arshal_funcs.go:44–46 and newTypedArshalers.
The callback descriptors are concatenated in input order. -/
def joinMarshalers (inputs : List (Option (MarshalerList α))) : Option (MarshalerList α) :=
  let present := inputs.filterMap id
  let callbacks := present.flatMap (·.callbacks)
  if callbacks.isEmpty then none else some ⟨callbacks, present.any (·.fromAny)⟩

theorem joinMarshalers_empty :
    joinMarshalers (α := α) [none, none] = none := rfl

theorem joinMarshalers_order (a b : α) :
    joinMarshalers [some ⟨[a], false⟩, none, some ⟨[b], true⟩] =
      some ⟨[a, b], true⟩ := rfl

theorem joinMarshalers_nested (a b c : α) :
    joinMarshalers [some ⟨[a], false⟩,
      joinMarshalers [some ⟨[b], true⟩, some ⟨[c], false⟩]] =
      some ⟨[a, b, c], true⟩ := rfl

theorem joinMarshalers_emptyFlag (a : α) :
    joinMarshalers [some ⟨[], true⟩, some ⟨[a], false⟩] =
      some ⟨[a], true⟩ := rfl

theorem joinMarshalers_onlyEmptyFlag :
    joinMarshalers (α := α) [some ⟨[], true⟩] = none := rfl

end GoLean.Encoding.Json
