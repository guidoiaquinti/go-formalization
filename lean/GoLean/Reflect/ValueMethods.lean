namespace GoLean.Reflect

structure MethodValue where
  shape : Nat
  variant : Nat
  route : Nat
  stored : Int

private def methods (v : MethodValue) : List String :=
  match v.shape with
  | 2 => ["Alpha","Zeta"]
  | 3 => ["Alpha","Beta","Zeta"]
  | 4 => ["Alpha","Beta"]
  | _ => []

def methodValueKind (v : MethodValue) : Nat :=
  [0,1,2,22,20,20,25,19][v.shape]?.getD 0

/-- Go 1.27.0, reflect/value.go:1910–1927 and 1950–1964.
Bound values are described by their receiver-free signatures and access flag. -/
def valueMethod (v : MethodValue) (index : Int) : Except String String :=
  if v.shape == 0 then .error "kind0"
  else if index < 0 then .error "bounds"
  else match (methods v)[index.toNat]? with
    | none => .error "bounds"
    | some name => if v.shape == 4 && v.variant == 0 then .error "nil-interface" else .ok name

def valueMethodByName (v : MethodValue) (name : String) : Except String String :=
  if v.shape == 0 then .error "kind0"
  else match (methods v).idxOf? name with
    | none => .ok "-"
    | some index => valueMethod v index

/-- Go 1.27.0, reflect/value.go:1931–1941. -/
def valueNumMethod (v : MethodValue) : Except String Nat :=
  if v.shape == 0 then .error "kind0" else .ok (methods v).length

private def boxed (v : MethodValue) : String :=
  match v.shape with
  | 1 => "bool"
  | 2 => s!"number:{v.stored}"
  | 3 => if v.variant < 2 then "ptr:nil" else "ptr:live"
  | 4 => if v.variant == 0 then "nil" else if v.variant == 1 then "ptr:nil" else "ptr:live"
  | 5 => if v.variant == 0 then "nil" else if v.variant == 1 then "ptr:nil"
    else if v.variant == 2 then s!"number:{v.stored}" else "ptr:live"
  | 6 => s!"struct:{v.stored}"
  | _ => s!"bound:{v.stored+10}"

/-- Go 1.27.0, reflect/value.go:1489–1511. -/
def valueInterface (v : MethodValue) : Except String String :=
  if v.shape == 0 then .error "kind0"
  else if v.route == 2 then .error "readonly" else .ok (boxed v)

/-- Go 1.27.0, reflect/value.go:1220–1255. Pointer dereference
is addressable; an unboxed interface value is not. -/
def valueElem (v : MethodValue) : Except String String :=
  let ro := v.route == 2
  if v.shape == 3 then
    if v.variant < 2 then .ok "-" else .ok s!"number:{v.stored}:true:{!ro}:{!ro}"
  else if v.shape == 4 || v.shape == 5 then
    if v.variant == 0 then .ok "-" else .ok s!"{boxed v}:false:false:{!ro}"
  else .error s!"kind{methodValueKind v}"

private def invalid : MethodValue := ⟨0,0,0,0⟩
theorem valueMethod_invalid (i : Int) : valueMethod invalid i = .error "kind0" := rfl
theorem valueMethodByName_invalid (name : String) : valueMethodByName invalid name = .error "kind0" := rfl
theorem valueNumMethod_invalid : valueNumMethod invalid = .error "kind0" := rfl
theorem valueInterface_invalid : valueInterface invalid = .error "kind0" := rfl
theorem valueElem_invalid : valueElem invalid = .error "kind0" := rfl

end GoLean.Reflect
