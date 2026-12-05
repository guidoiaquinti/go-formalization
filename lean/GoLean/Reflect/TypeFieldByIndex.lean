import GoLean.Reflect.TypeField

namespace GoLean.Reflect.TypeFieldByIndex

open TypeField (RawField Field makeField)

inductive Descriptor where
  | struct (fields : List RawField)
  | other (name : String) (structElement : Option Nat := none)

abbrev Types := Nat → Descriptor

def nestedType (types : Types) (identity : Nat) : Nat :=
  match types identity with
  | .other _ (some element) =>
    match types element with
    | .struct _ => element
    | .other .. => identity
  | _ => identity

def direct (types : Types) (identity : Nat) (index : Int) : Except String Field :=
  match types identity with
  | .other name _ => .error ("reflect: Field of non-struct type " ++ name)
  | .struct fields => TypeField.typeField (.struct fields) index

def walk (types : Types) (current : Field) : List Int → Except String Field
  | [] => .ok current
  | index :: rest => do
    let field ← direct types (nestedType types current.typeIdentity) index
    walk types field rest

def emptyField (identity : Nat) : Field := ⟨0, identity, 0, 0, 0, [], false⟩

/-- Go 1.27.0, src/reflect/type.go:780–785 and 1216–1229.
The receiver must be a struct. Success returns only the final field, using
its declaring struct's offset and singleton index. -/
def fieldByIndex (types : Types) (identity : Nat) : List Int → Except String Field :=
  fun path =>
    match types identity with
    | .other name _ => .error ("reflect: FieldByIndex of non-struct type " ++ name)
    | .struct _ =>
      match path with
      | [] => .ok (emptyField identity)
      | index :: rest => do
        let first ← direct types identity index
        walk types first rest

theorem empty_path (types : Types) (identity : Nat) (fields : List RawField)
    (h : types identity = .struct fields) :
    fieldByIndex types identity [] = .ok ⟨0, identity, 0, 0, 0, [], false⟩ := by
  simp [fieldByIndex, h, emptyField]

theorem receiver_precedence (types : Types) (identity : Nat) (name : String)
    (element : Option Nat) (path : List Int) (h : types identity = .other name element) :
    fieldByIndex types identity path =
      .error ("reflect: FieldByIndex of non-struct type " ++ name) := by
  simp [fieldByIndex, h]

private theorem walk_eq_fold (types : Types) (current : Field) (path : List Int) :
    walk types current path =
      path.foldlM (fun field index => direct types (nestedType types field.typeIdentity) index)
        current := by
  induction path generalizing current with
  | nil => rfl
  | cons index rest ih =>
    simp only [walk, List.foldlM_cons]
    simp only [ih]

theorem nonempty_path (types : Types) (identity : Nat) (fields : List RawField)
    (first : Int) (rest : List Int) (receiver : types identity = .struct fields) :
    fieldByIndex types identity (first :: rest) =
      (TypeField.typeField (.struct fields) first >>= fun initial =>
        rest.foldlM
          (fun field index => direct types (nestedType types field.typeIdentity) index)
          initial) := by
  simp [fieldByIndex, direct, receiver, walk_eq_fold]

theorem pointer_step (types : Types) (current : Field) (index : Int) (rest : List Int)
    (name : String) (element : Nat) (fields : List RawField)
    (pointer : types current.typeIdentity = .other name (some element))
    (pointee : types element = .struct fields) :
    walk types current (index :: rest) =
      (TypeField.typeField (.struct fields) index >>= fun selected => walk types selected rest) := by
  simp [walk, nestedType, pointer, pointee, direct]

theorem struct_step (types : Types) (current : Field) (index : Int) (rest : List Int)
    (fields : List RawField) (parent : types current.typeIdentity = .struct fields) :
    walk types current (index :: rest) =
      (TypeField.typeField (.struct fields) index >>= fun selected => walk types selected rest) := by
  simp [walk, nestedType, parent, direct]

theorem scalar_step (types : Types) (current : Field) (index : Int) (rest : List Int)
    (name : String) (parent : types current.typeIdentity = .other name none) :
    walk types current (index :: rest) = .error ("reflect: Field of non-struct type " ++ name) := by
  simp [walk, nestedType, parent, direct]
  rfl

theorem no_double_deref (types : Types) (current : Field) (index : Int) (rest : List Int)
    (name elementName : String) (element : Nat) (next : Option Nat)
    (pointer : types current.typeIdentity = .other name (some element))
    (pointee : types element = .other elementName next) :
    walk types current (index :: rest) = .error ("reflect: Field of non-struct type " ++ name) := by
  simp [walk, nestedType, pointer, pointee, direct]
  rfl

theorem final_field (types : Types) (current : Field) (fields : List RawField)
    (index : Nat) (within : index < fields.length)
    (parent : types (nestedType types current.typeIdentity) = .struct fields) :
    walk types current [Int.ofNat index] = .ok (makeField fields[index] index) := by
  simp [walk, direct, parent, TypeField.typeField, within]
  rfl

end GoLean.Reflect.TypeFieldByIndex
