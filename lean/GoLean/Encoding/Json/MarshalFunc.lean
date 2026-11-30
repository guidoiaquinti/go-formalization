namespace GoLean.Encoding.Json

inductive MarshalFuncError where
  | callback (unsupported : Bool)
  | syntax
  | other

/-- Go 1.27.0 encoding/json/v2/arshal_funcs.go:168–197. The callback and
value-writing results are inputs. Error strings here identify wrapping paths. -/
def marshalFunc (legacy : Bool) (callback : Except MarshalFuncError (List Nat))
    (writeValue : List Nat → Except MarshalFuncError Unit) : Except String Unit :=
  match callback with
  | .error err =>
    let cause := match err with
      | .callback true => "unsupported"
      | _ => "callback"
    .error ((if legacy then "legacy " else "semantic ") ++ cause)
  | .ok bytes =>
    match writeValue bytes with
    | .ok () => .ok ()
    | .error err =>
      if legacy then .error "legacy write"
      else match err with
        | .syntax => .error "semantic write"
        | _ => .error "write"

theorem marshalFunc_unsupported (write : List Nat → Except MarshalFuncError Unit) :
    marshalFunc false (.error (.callback true)) write = .error "semantic unsupported" ∧
    marshalFunc true (.error (.callback true)) write = .error "legacy unsupported" :=
  ⟨rfl, rfl⟩

theorem marshalFunc_syntax (bytes : List Nat) :
    marshalFunc false (.ok bytes) (fun _ => .error .syntax) = .error "semantic write" ∧
    marshalFunc true (.ok bytes) (fun _ => .error .syntax) = .error "legacy write" :=
  ⟨rfl, rfl⟩

theorem marshalFunc_success (legacy : Bool) (bytes : List Nat) :
    marshalFunc legacy (.ok bytes) (fun _ => .ok ()) = .ok () := rfl

end GoLean.Encoding.Json
