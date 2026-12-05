import GoLean.Reflect.TypeFieldByIndex

namespace GoLean.Reflect.StructFieldByIndex

open GoLean.Reflect.TypeField (RawField Field typeField)
open GoLean.Reflect.TypeFieldByIndex (Descriptor Types fieldByIndex direct nestedType)

/-- Go 1.27.0, src/reflect/type.go:1216–1229. The receiver is a
genuine struct, so reuse the proven struct branch of the public model. -/
def structFieldByIndex (types : Types) (identity : Nat) (path : List Int) : Except String Field :=
  fieldByIndex types identity path

theorem structFieldByIndex_empty (types : Types) (identity : Nat) (fields : List RawField)
    (receiver : types identity = .struct fields) :
    structFieldByIndex types identity [] = .ok ⟨0, identity, 0, 0, 0, [], false⟩ :=
  GoLean.Reflect.TypeFieldByIndex.empty_path types identity fields receiver

theorem structFieldByIndex_nonempty (types : Types) (identity : Nat) (fields : List RawField)
    (first : Int) (rest : List Int) (receiver : types identity = .struct fields) :
    structFieldByIndex types identity (first :: rest) =
      (typeField (.struct fields) first >>= fun initial =>
        rest.foldlM
          (fun field index => direct types (nestedType types field.typeIdentity) index)
          initial) :=
  GoLean.Reflect.TypeFieldByIndex.nonempty_path types identity fields first rest receiver

end GoLean.Reflect.StructFieldByIndex
