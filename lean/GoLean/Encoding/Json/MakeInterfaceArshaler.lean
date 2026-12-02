namespace GoLean.Encoding.Json

inductive InterfaceArshalerValue where
  | nil
  | scalar (typeName value : String)
  | pointer (depth : Nat) (nonNil : Bool) (value : Option String)

/-- The unmarshal path in Go 1.27.0 arshal_default.go:1856–1951.
Models successful token reads into an any destination. Representation of
the dynamic type and all operations of its delegated codec are supplied. -/
def makeInterfaceArshaler (legacy null : Bool) (current : InterfaceArshalerValue)
    (decode : InterfaceArshalerValue → InterfaceArshalerValue × String) :
    InterfaceArshalerValue × String :=
  let prepared := if legacy then
    match current with
    | .pointer _ true _ => current
    | _ => .nil
    else current
  if null then
    match prepared with
    | .pointer (depth + 2) true _ =>
      if legacy then (.pointer (depth + 2) true none, "ok") else (.nil, "ok")
    | _ => (.nil, "ok")
  else decode prepared

theorem makeInterfaceArshaler_legacyNullPointer (depth : Nat) (old : Option String)
    (decode : InterfaceArshalerValue → InterfaceArshalerValue × String) :
    makeInterfaceArshaler true true (.pointer (depth + 2) true old) decode =
      (.pointer (depth + 2) true none, "ok") := rfl

theorem makeInterfaceArshaler_commitsModernDecode (value : InterfaceArshalerValue)
    (decode : InterfaceArshalerValue → InterfaceArshalerValue × String) :
    makeInterfaceArshaler false false value decode = decode value := rfl

end GoLean.Encoding.Json
