import GoLean.Reflect.MapIter

namespace GoLean.Reflect

abbrev MapEntry := Nat × Nat

structure MapProfile where
  kind : Nat
  nil : Bool
  readOnly : Bool
  entries : List MapEntry

private def requireMap (m : MapProfile) : Except String Unit :=
  if m.kind == 21 then .ok () else .error s!"kind{m.kind}"

/-- Go 1.27.0, reflect/map.go:182–213. Returned map elements are copies;
an unexported map or key makes that result read-only. -/
def valueMapIndex (m : MapProfile) (key keyMode : Nat) : Except String (Option (Nat × Bool)) := do
  requireMap m
  if keyMode == 2 then throw "type"
  return (m.entries.find? (fun e => e.1 == key)).map (fun e => (e.2,m.readOnly || keyMode == 1))

/-- Go 1.27.0, reflect/map.go:246–276. A result is considered by its
key membership, without choosing an order for Go map iteration. -/
def valueMapKeys (m : MapProfile) : Except String (List Nat) := do
  requireMap m
  return m.entries.map Prod.fst

/-- Go 1.27.0, reflect/map.go:422–430. -/
def valueMapRange (m : MapProfile) : Except String MapIter.Iterator := do
  requireMap m
  return ⟨some m.entries,.fresh⟩

/-- Go 1.27.0, reflect/map.go:439–485. -/
def valueSetMapIndex (m : MapProfile) (key keyMode elemMode : Nat) : Except String (List MapEntry) := do
  requireMap m
  if m.readOnly || keyMode == 1 then throw "readonly"
  if keyMode == 2 then throw "type"
  let rest := m.entries.filter (fun e => e.1 != key)
  if elemMode == 0 then return rest
  if elemMode == 2 then throw "readonly"
  if elemMode == 3 then throw "type"
  if m.nil then throw "nil-map"
  return (key,90) :: rest

private def checkDestination (sourceReadOnly : Bool) (mode : Nat) : Except String Unit :=
  if mode == 5 then .error "kind0"
  else if mode == 2 then .error "readonly"
  else if mode == 1 then .error "unaddressable"
  else if sourceReadOnly then .error "readonly"
  else if mode == 3 then .error "type"
  else .ok ()

/-- Go 1.27.0, reflect/map.go:307–330 and 351–374. The function
reads the current entry without moving the iterator. -/
def valueSetIterKey (it : MapIter.Iterator) (sourceReadOnly : Bool) (mode : Nat) : Except String Nat := do
  match it.position with
  | .fresh => throw "fresh"
  | .exhausted => throw "exhausted"
  | .current entry _ =>
    checkDestination sourceReadOnly mode
    return entry.1

def valueSetIterValue (it : MapIter.Iterator) (sourceReadOnly : Bool) (mode : Nat) : Except String Nat := do
  match it.position with
  | .fresh => throw "fresh"
  | .exhausted => throw "exhausted"
  | .current entry _ =>
    checkDestination sourceReadOnly mode
    return entry.2

private def invalid : MapProfile := ⟨0,false,false,[]⟩
theorem valueMapIndex_invalid (k m : Nat) : valueMapIndex invalid k m = .error "kind0" := rfl
theorem valueMapKeys_invalid : valueMapKeys invalid = .error "kind0" := rfl
theorem valueMapRange_invalid : valueMapRange invalid = .error "kind0" := rfl
theorem valueSetMapIndex_invalid (k m e : Nat) : valueSetMapIndex invalid k m e = .error "kind0" := rfl
theorem valueSetIterKey_fresh (map : Option (List MapEntry)) (ro : Bool) (mode : Nat) :
    valueSetIterKey ⟨map,.fresh⟩ ro mode = .error "fresh" := rfl
theorem valueSetIterValue_fresh (map : Option (List MapEntry)) (ro : Bool) (mode : Nat) :
    valueSetIterValue ⟨map,.fresh⟩ ro mode = .error "fresh" := rfl

end GoLean.Reflect
