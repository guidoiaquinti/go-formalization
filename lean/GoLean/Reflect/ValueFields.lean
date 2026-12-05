namespace GoLean.Reflect

inductive FieldShape
  | invalid
  | other
  | number (value : Nat)
  | object (identity : Nat) (fields : List (String × Bool × Bool × FieldShape))
  | pointer (nil : Bool) (target : FieldShape)

structure FieldValue where
  shape : FieldShape
  addressable : Bool
  sticky : Bool
  embedding : Bool

def fieldKind : FieldShape → Nat
  | .invalid => 0
  | .other => 1
  | .number _ => 2
  | .object .. => 25
  | .pointer .. => 22

private def bad (v : FieldValue) : String := s!"kind{fieldKind v.shape}"

/-- Go 1.27.0, reflect/value.go:1264–1304. -/
def valueField (v : FieldValue) (index : Int) : Except String FieldValue :=
  match v.shape with
  | .object _ fields =>
    if index < 0 then .error "bounds" else
      match fields[index.toNat]? with
      | none => .error "bounds"
      | some (_,embedded,hidden,shape) => .ok
        ⟨shape,v.addressable,v.sticky || (hidden && !embedded),hidden && embedded⟩
  | _ => .error (bad v)

private def traverse (v : FieldValue) (path : List Int) : Except String FieldValue :=
  path.foldlM (fun current index => do
    let current ← match current.shape with
      | .pointer true _ => .error "nil"
      | .pointer false target =>
        .ok ⟨target,true,current.sticky || current.embedding,false⟩
      | _ => .ok current
    valueField current index) v

/-- Go 1.27.0, reflect/value.go:1309–1327. -/
def valueFieldByIndex (v : FieldValue) (path : List Int) : Except String FieldValue :=
  if path.length == 1 then valueField v path[0]!
  else if fieldKind v.shape != 25 then .error (bad v) else traverse v path

/-- Go 1.27.0, reflect/value.go:1332–1349. The nil-pointer
outcome is a returned error, while other invalid steps panic. -/
def valueFieldByIndexErr (v : FieldValue) (path : List Int) : Except String (Option FieldValue) :=
  match valueFieldByIndex v path with
  | .ok value => .ok (some value)
  | .error "nil" => .ok none
  | .error other => .error other

private def locate (predicate : String → Bool) : Nat → List (FieldShape × List Int) → Option (List Int)
  | 0, _ => none
  | fuel+1, current => Id.run do
    let mut matched : List (List Int) := []
    let mut following : List (FieldShape × List Int) := []
    for (shape,path) in current do
      let .object _ fields := shape | continue
      for ((name,emb,_,child),index) in fields.zipIdx do
        let childPath := path ++ [Int.ofNat index]
        if predicate name then
          matched := childPath :: matched
        if emb then
          let unwrapped := match child with | .pointer _ t => t | _ => child
          following := (unwrapped, childPath) :: following
    match matched with
    | [] => return locate predicate fuel following.reverse
    | [path] => return some path
    | _ => return none

private def find (v : FieldValue) (predicate : String → Bool) : Except String FieldValue :=
  if fieldKind v.shape != 25 then .error (bad v) else
    match locate predicate 5 [(v.shape,[])] with
    | none => .ok ⟨.invalid,false,false,false⟩
    | some path => valueFieldByIndex v path

/-- Go 1.27.0, reflect/value.go:1354–1360 and reflect/type.go field
lookup. This bounded family has at most three levels. -/
def valueFieldByName (v : FieldValue) (name : String) : Except String FieldValue :=
  find v (· == name)

/-- Go 1.27.0, reflect/value.go:1366–1371. Panicking predicate
profiles fail on their first invocation on a valid nonempty struct. -/
def valueFieldByNameFunc (v : FieldValue) (predicate : String → Bool) (panics : Bool) :
    Except String FieldValue :=
  if fieldKind v.shape == 0 then .error "nil-type"
  else if fieldKind v.shape != 25 then .error (bad v)
  else if panics then .error "callback" else find v predicate

/-- Go 1.27.0, reflect/value.go:1966–1970. -/
def valueNumField (v : FieldValue) : Except String Nat :=
  match v.shape with
  | .object _ fields => .ok fields.length
  | _ => .error (bad v)

private def invalid : FieldValue := ⟨.invalid,false,false,false⟩
theorem valueField_invalid (i : Int) : valueField invalid i = .error "kind0" := rfl
theorem valueFieldByIndex_invalid : valueFieldByIndex invalid [] = .error "kind0" := rfl
theorem valueFieldByIndexErr_invalid : valueFieldByIndexErr invalid [] = .error "kind0" := rfl
theorem valueFieldByName_invalid (name : String) : valueFieldByName invalid name = .error "kind0" := rfl
theorem valueFieldByNameFunc_invalid (p : String → Bool) (panics : Bool) :
    valueFieldByNameFunc invalid p panics = .error "nil-type" := rfl
theorem valueNumField_invalid : valueNumField invalid = .error "kind0" := rfl

end GoLean.Reflect
