namespace GoLean.Reflect

structure AssignValue where
  kind : Nat
  route : Nat
  byteSlice : Bool

private def gate (dst : AssignValue) : Except String Unit :=
  if dst.kind == 0 then .error "kind0"
  else if dst.route == 2 then .error "readonly"
  else if dst.route == 0 then .error "unaddressable" else .ok ()

private def required (dst : AssignValue) (kind : Nat) : Except String Unit := do
  gate dst
  if dst.kind != kind then throw s!"kind{dst.kind}"

/-- Go 1.27.0, reflect/value.go:2164–2182. Compatibility is supplied
by the model's finite descriptor catalog. -/
def valueSet (dst : AssignValue) (source : Nat) (compatible : Bool) (data : String) : Except String String := do
  gate dst
  if source == 0 then throw "kind0"
  if source == 3 then throw "readonly"
  if !compatible then throw "type"
  return data

/-- Go 1.27.0, reflect/value.go:2194–2201. -/
def valueSetBytes (dst : AssignValue) (data : String) : Except String String := do
  required dst 23
  if !dst.byteSlice then throw "non-byte-slice"
  return data

/-- Go 1.27.0, reflect/value.go:2320–2325. Opaque identifiers
stand for nil and owned pointers. -/
def valueSetPointer (dst : AssignValue) (data : String) : Except String String := do
  required dst 26
  return data

/-- Go 1.27.0, reflect/value.go:2328–2333. -/
def valueSetString (dst : AssignValue) (data : String) : Except String String := do
  required dst 24
  return data

/-- Go 1.27.0, reflect/swapper.go:18–76. All selected element fast
paths implement the same swap on identities, with a pre-write bounds check.
The modeled backing includes the tail beyond the visible slice length. -/
def swapper (kind length : Nat) (data : List Nat) (i j : Int) :
    Except String (Bool × List Nat) :=
  if kind != 23 then .error s!"kind{kind}"
  else if i < 0 || j < 0 || i ≥ length || j ≥ length then .ok (false,data)
  else
    let x := data[i.toNat]?.getD 0
    let y := data[j.toNat]?.getD 0
    .ok (true,(data.set i.toNat y).set j.toNat x)

theorem valueSet_invalid (s : Nat) (ok : Bool) (x : String) :
    valueSet ⟨0,1,false⟩ s ok x = .error "kind0" := rfl
theorem valueSetBytes_wrong (x : String) : valueSetBytes ⟨23,1,false⟩ x = .error "non-byte-slice" := rfl
theorem valueSetPointer_hidden (x : String) : valueSetPointer ⟨26,2,false⟩ x = .error "readonly" := rfl
theorem valueSetString_addressable (x : String) : valueSetString ⟨24,1,false⟩ x = .ok x := rfl
theorem swapper_empty (data : List Nat) : swapper 23 0 data 0 0 = .ok (false,data) := rfl

end GoLean.Reflect
