import GoLean.Encoding.Json.JoinMarshalers

namespace GoLean.Encoding.Json

/-- Go 1.27.0 encoding/json/v2/arshal_funcs.go:67–69. Both wrappers use
newTypedArshalers to join the corresponding callback descriptors. -/
def joinUnmarshalers (inputs : List (Option (MarshalerList α))) : Option (MarshalerList α) :=
  joinMarshalers inputs

theorem joinUnmarshalers_empty :
    joinUnmarshalers (α := α) [none, none] = none :=
  joinMarshalers_empty

theorem joinUnmarshalers_order (a b : α) :
    joinUnmarshalers [some ⟨[a], false⟩, none, some ⟨[b], true⟩] =
      some ⟨[a, b], true⟩ := joinMarshalers_order a b

theorem joinUnmarshalers_nested (a b c : α) :
    joinUnmarshalers [some ⟨[a], false⟩,
      joinUnmarshalers [some ⟨[b], true⟩, some ⟨[c], false⟩]] =
      some ⟨[a, b, c], true⟩ := joinMarshalers_nested a b c

end GoLean.Encoding.Json
