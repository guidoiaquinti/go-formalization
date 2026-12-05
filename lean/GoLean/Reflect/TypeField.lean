namespace GoLean.Reflect.TypeField

structure RawField where
  name : Nat
  typeIdentity : Nat
  tag : Nat
  offset : Nat
  owner : Nat
  exported : Bool
  anonymous : Bool

structure Field where
  name : Nat
  typeIdentity : Nat
  tag : Nat
  offset : Nat
  packagePath : Nat
  index : List Nat
  anonymous : Bool

inductive Descriptor where
  | struct (fields : List RawField)
  | other (name : String)

def makeField (raw : RawField) (index : Nat) : Field :=
  ⟨raw.name, raw.typeIdentity, raw.tag, raw.offset, (if raw.exported then 0 else raw.owner),
    [index], raw.anonymous⟩

/-- Go 1.27.0, src/reflect/type.go:772–778 and 1167–1202.
Check the kind before the index. A successful lookup uses the
original field metadata and returns a singleton direct index path. -/
def typeField (descriptor : Descriptor) (index : Int) : Except String Field :=
  match descriptor with
  | .other name => .error ("reflect: Field of non-struct type " ++ name)
  | .struct fields =>
    if index < 0 then .error "reflect: Field index out of bounds"
    else
      match fields[index.toNat]? with
      | some field => .ok (makeField field index.toNat)
      | none => .error "reflect: Field index out of bounds"

theorem typeField_valid (fields : List RawField) (index : Nat) (within : index < fields.length) :
    typeField (.struct fields) (Int.ofNat index) =
      let f := fields[index]'within
      .ok ⟨f.name, f.typeIdentity, f.tag, f.offset, (if f.exported then 0 else f.owner),
        [index], f.anonymous⟩ := by
  simp [typeField, makeField, within]

theorem typeField_negative (fields : List RawField) (index : Int) (negative : index < 0) :
    typeField (.struct fields) index = .error "reflect: Field index out of bounds" := by
  simp [typeField, negative]

theorem typeField_past_end (fields : List RawField) (index : Nat) (outside : fields.length ≤ index) :
    typeField (.struct fields) (Int.ofNat index) = .error "reflect: Field index out of bounds" := by
  simp [typeField, List.getElem?_eq_none outside]

theorem typeField_nonstruct (name : String) (index : Int) :
    typeField (.other name) index = .error ("reflect: Field of non-struct type " ++ name) := rfl

end GoLean.Reflect.TypeField
