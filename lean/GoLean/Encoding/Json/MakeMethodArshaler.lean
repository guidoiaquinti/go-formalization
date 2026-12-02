namespace GoLean.Encoding.Json

inductive MarshalMethodResult where
  | success (output : String)
  | streamSuccess (output : String) (singular : Bool)
  | streamUnsupported (changed : Bool)

structure MarshalMethod where
  needsAddress : Bool
  result : MarshalMethodResult

private def invokeMarshalMethods (fallback : String) (legacy forced : Bool) :
    List MarshalMethod → Except String String
  | [] => .ok fallback
  | method :: rest =>
    if legacy && forced && method.needsAddress then
      invokeMarshalMethods fallback legacy forced rest
    else
      match method.result with
      | .success output => .ok output
      | .streamSuccess output singular =>
        if singular then .ok output else .error "singular"
      | .streamUnsupported changed =>
        if changed then .error "mutation" else invokeMarshalMethods fallback legacy forced rest

/-- Marshal method chain in Go 1.27.0 arshal_methods.go:168–293.
Methods are supplied in installation order, from MarshalText through
MarshalJSONTo. The inputs describe method-set and callback observations in
root value contexts. The incoming arshaler is assumed to be default. -/
def makeMethodArshaler (pointerOrInterface legacy forced : Bool) (fallback : String)
    (methods : List MarshalMethod) : Bool × Except String String :=
  if pointerOrInterface then (false, .ok fallback)
  else (!methods.isEmpty, invokeMarshalMethods fallback legacy forced methods.reverse)

theorem makeMethodArshaler_unsupportedFallsBack (fallback previous : String) (forced : Bool) :
    makeMethodArshaler false false forced fallback
      [⟨false, .success previous⟩, ⟨true, .streamUnsupported false⟩] =
      (true, .ok previous) := rfl

theorem makeMethodArshaler_unsupportedMutation (fallback previous : String) (forced : Bool) :
    makeMethodArshaler false false forced fallback
      [⟨false, .success previous⟩, ⟨true, .streamUnsupported true⟩] =
      (true, .error "mutation") := rfl

end GoLean.Encoding.Json
