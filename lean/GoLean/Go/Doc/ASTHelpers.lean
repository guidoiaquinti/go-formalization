namespace GoLean.Go.Doc

/-- Slice nilness and capacity are observable separately from ordered members.
A missing member represents a nil field pointer. -/
structure FieldSlice where
  members : Option (List (Option Nat))
  capacity : Nat

inductive FieldsExpr where
  | structureType (fieldList : Option (Option FieldSlice))
  | interfaceType (fieldList : Option (Option FieldSlice))
  | other

private def nilFields : FieldSlice := ⟨none, 0⟩

/-- Go 1.27.0, src/go/doc/reader.go:347–360. The outer option represents
a typed nil expression and the inner option a nil field-list pointer. -/
def fields : FieldsExpr → Except Unit (FieldSlice × Bool)
  | .structureType none | .interfaceType none => .error ()
  | .structureType (some fieldList) => .ok (fieldList.getD nilFields, true)
  | .interfaceType (some fieldList) => .ok (fieldList.getD nilFields, false)
  | .other => .ok (nilFields, false)

theorem fields_struct (list : Option FieldSlice) :
    fields (.structureType (some list)) = .ok (list.getD nilFields, true) := rfl

theorem fields_interface (list : Option FieldSlice) :
    fields (.interfaceType (some list)) = .ok (list.getD nilFields, false) := rfl

theorem fields_other : fields .other = .ok (nilFields, false) := rfl

theorem fields_typedNil :
    fields (.structureType none) = .error () ∧ fields (.interfaceType none) = .error () :=
  ⟨rfl, rfl⟩

structure ConstIdent where
  name : List Nat
  pos : Int

inductive ConstTypeExpr where
  | ident (id : Option ConstIdent)
  | selector (selector : Option (Option (Option ConstIdent) × Option ConstIdent))
  | other

inductive ConstTypeCopy where
  | ident (id : ConstIdent)
  | selector (qualifier selected : ConstIdent)

/-- Go 1.27.0, src/go/doc/exports.go:253–267. Returned nodes carry only
new identifier names and positions, so no input object link is retained.
For a selector, the first inner option represents the qualifier type
assertion and the second represents a potentially nil asserted identifier. -/
def copyConstType (typ : ConstTypeExpr) (pos : Int) :
    Except Unit (Option ConstTypeCopy) :=
  match typ with
  | .ident none | .selector none => .error ()
  | .ident (some id) => .ok (some (.ident ⟨id.name, pos⟩))
  | .selector (some (none, _)) | .other => .ok none
  | .selector (some (some none, _)) | .selector (some (some _, none)) => .error ()
  | .selector (some (some (some id), some sel)) =>
    .ok (some (.selector ⟨id.name, pos⟩ ⟨sel.name, 0⟩))

theorem copyConstType_ident (id : ConstIdent) (pos : Int) :
    copyConstType (.ident (some id)) pos = .ok (some (.ident ⟨id.name, pos⟩)) := rfl

theorem copyConstType_selector (id sel : ConstIdent) (pos : Int) :
    copyConstType (.selector (some (some (some id), some sel))) pos =
      .ok (some (.selector ⟨id.name, pos⟩ ⟨sel.name, 0⟩)) := rfl

theorem copyConstType_unsupported (sel : Option ConstIdent) (pos : Int) :
    copyConstType .other pos = .ok none ∧
    copyConstType (.selector (some (none, sel))) pos = .ok none := ⟨rfl, rfl⟩

theorem copyConstType_typedNil (id sel : Option ConstIdent) (pos : Int) :
    copyConstType (.ident none) pos = .error () ∧
    copyConstType (.selector none) pos = .error () ∧
    copyConstType (.selector (some (some none, sel))) pos = .error () ∧
    copyConstType (.selector (some (some id, none))) pos = .error () := by
  cases id <;> exact ⟨rfl, rfl, rfl, rfl⟩

end GoLean.Go.Doc
