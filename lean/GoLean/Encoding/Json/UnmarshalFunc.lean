namespace GoLean.Encoding.Json

inductive UnmarshalFuncFailure where
  | callback | unsupported

/-- Go 1.27.0 encoding/json/v2/arshal_funcs.go:255–279. The read and
callback outcomes are inputs. Errors are projected onto their wrapping paths. -/
def unmarshalFunc (legacy : Bool) (read : Except String (List Nat))
    (callback : List Nat → α → α × Option UnmarshalFuncFailure) (destination : α) :
    α × Except String Unit :=
  match read with
  | .error err => (destination, .error err)
  | .ok bytes =>
    let (next, failure) := callback bytes destination
    match failure with
    | none => (next, .ok ())
    | some err =>
      let cause := match err with
        | .callback => "callback"
        | .unsupported => "unsupported"
      (next, .error ((if legacy then "legacy " else "semantic ") ++ cause))

theorem unmarshalFunc_readError (legacy : Bool) (err : String)
    (callback : List Nat → α → α × Option UnmarshalFuncFailure) (destination : α) :
    unmarshalFunc legacy (.error err) callback destination = (destination, .error err) := rfl

theorem unmarshalFunc_callbackError (bytes : List Nat) (initial changed : α) :
    unmarshalFunc true (.ok bytes) (fun _ _ => (changed, some .callback)) initial =
      (changed, .error "legacy callback") ∧
    unmarshalFunc false (.ok bytes) (fun _ _ => (changed, some .callback)) initial =
      (changed, .error "semantic callback") := ⟨rfl, rfl⟩

theorem unmarshalFunc_unsupported (bytes : List Nat) (initial changed : α) :
    unmarshalFunc false (.ok bytes) (fun _ _ => (changed, some .unsupported)) initial =
      (changed, .error "semantic unsupported") := rfl

end GoLean.Encoding.Json
