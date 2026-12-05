namespace GoLean.Reflect

structure SequenceValue where
  kind : Nat
  length : Nat
  capacity : Nat
  data : List Nat
  addressable : Bool
  readOnly : Bool
  nil : Bool
  arrayPtr : Bool
  namedSlice : Bool

private def bad (v : SequenceValue) : String := s!"kind{v.kind}"

/-- Go 1.27.0, reflect/value.go:1861–1888. -/
def valueLen (v : SequenceValue) : Except String Nat :=
  if v.kind == 22 then if v.arrayPtr then .ok v.length else .error "ptr"
  else if [17,18,21,23,24].contains v.kind then .ok v.length else .error (bad v)

/-- Go 1.27.0, reflect/value.go:1155–1179. -/
def valueCap (v : SequenceValue) : Except String Nat :=
  if v.kind == 22 then if v.arrayPtr then .ok v.capacity else .error "ptr"
  else if [17,18,23].contains v.kind then .ok v.capacity else .error (bad v)

structure SequenceElement where
  byte : Nat
  addressable : Bool
  writable : Bool
  exported : Bool
  definedByte : Bool

/-- Go 1.27.0, reflect/value.go:1400–1439. -/
def valueIndex (v : SequenceValue) (index : Int) : Except String SequenceElement :=
  if ![17,23,24].contains v.kind then .error (bad v)
  else if index < 0 || index ≥ v.length then
    .error (if v.kind == 17 then "array-bounds" else if v.kind == 23 then "slice-bounds" else "string-bounds")
  else
    let addr := v.kind == 23 || v.kind == 17 && v.addressable
    .ok ⟨v.data[index.toNat]?.getD 0,addr,addr && !v.readOnly,!v.readOnly,v.kind != 24⟩

structure SequenceWindow where
  length : Nat
  capacity : Nat
  data : List Nat
  addressable : Bool
  writable : Bool
  exported : Bool
  nil : Bool
  identity : String

private def window (v : SequenceValue) (i j k : Int) : SequenceWindow :=
  let string := v.kind == 24
  let addr := string && v.addressable
  ⟨(j-i).toNat,(k-i).toNat,(v.data.drop i.toNat).take (j-i).toNat,addr,addr && !v.readOnly,!v.readOnly,
    !string && v.nil,if string then "text" else if v.namedSlice then "named" else "slice"⟩

/-- Go 1.27.0, reflect/value.go:2337–2394. -/
def valueSlice (v : SequenceValue) (i j : Int) : Except String SequenceWindow :=
  if ![17,23,24].contains v.kind then .error (bad v)
  else if v.kind == 17 && !v.addressable then .error "unaddressable"
  else
    let cap := if v.kind == 24 then v.length else v.capacity
    if i < 0 || j < i || j > cap then .error (if v.kind == 24 then "string-bounds" else "slice-bounds")
    else .ok (window v i j (if v.kind == 24 then j else Int.ofNat cap))

/-- Go 1.27.0, reflect/value.go:2399–2448. -/
def valueSlice3 (v : SequenceValue) (i j k : Int) : Except String SequenceWindow :=
  if ![17,23].contains v.kind then .error (bad v)
  else if v.kind == 17 && !v.addressable then .error "unaddressable"
  else if i < 0 || j < i || k < j || k > v.capacity then .error "slice-bounds"
  else .ok (window v i j k)

private def invalid : SequenceValue := ⟨0,0,0,[],false,false,false,false,false⟩
theorem valueLen_invalid : valueLen invalid = .error "kind0" := rfl
theorem valueCap_invalid : valueCap invalid = .error "kind0" := rfl
theorem valueIndex_invalid (i : Int) : valueIndex invalid i = .error "kind0" := rfl
theorem valueSlice_invalid (i j : Int) : valueSlice invalid i j = .error "kind0" := rfl
theorem valueSlice3_invalid (i j k : Int) : valueSlice3 invalid i j k = .error "kind0" := rfl

end GoLean.Reflect
