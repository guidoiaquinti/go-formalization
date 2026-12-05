import GoLean.Reflect.TypeField

namespace GoLean.Reflect.StructField

open GoLean.Reflect.TypeField (RawField Field typeField)

/-- Go 1.27.0, src/reflect/type.go:1167–1202. Reuse the struct branch
of the public model. Index is projected by content and is read-only. -/
def structField (fields : List RawField) (index : Int) : Except String Field :=
  typeField (.struct fields) index

theorem structField_valid (fields : List RawField) (index : Nat) (within : index < fields.length) :
    structField fields (Int.ofNat index) =
      let f := fields[index]'within
      .ok ⟨f.name, f.typeIdentity, f.tag, f.offset, (if f.exported then 0 else f.owner),
        [index], f.anonymous⟩ :=
  GoLean.Reflect.TypeField.typeField_valid fields index within

theorem structField_negative (fields : List RawField) (index : Int) (negative : index < 0) :
    structField fields index = .error "reflect: Field index out of bounds" :=
  GoLean.Reflect.TypeField.typeField_negative fields index negative

theorem structField_past_end (fields : List RawField) (index : Nat) (outside : fields.length ≤ index) :
    structField fields (Int.ofNat index) = .error "reflect: Field index out of bounds" :=
  GoLean.Reflect.TypeField.typeField_past_end fields index outside

end GoLean.Reflect.StructField
