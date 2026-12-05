namespace GoLean.Fmt

inductive PrintField where
  | integer (value : Int)
  | pointer (value : Option Int)
  | interface (value : Option PrintField)

structure PrintFieldResult where
  field : PrintField
  addressable : Bool
  accessible : Bool

/-- Go 1.27.0 fmt/print.go:334–342. Reflection field selection supplies the
field descriptor. Dereferencing a non-nil interface yields a nonaddressable
dynamic value while preserving its accessibility restrictions. -/
def getField (fields : List (PrintField × Bool)) (addressable : Bool) (index : Nat) :
    Option PrintFieldResult :=
  (fields[index]?).map fun (field, exported) =>
    match field with
    | .interface (some value) => ⟨value, false, exported⟩
    | _ => ⟨field, addressable, exported⟩

theorem getField_interface (value : PrintField) (exported addressable : Bool) :
    getField [(.interface (some value), exported)] addressable 0 =
      some ⟨value, false, exported⟩ := rfl

theorem getField_nil_interface (exported addressable : Bool) :
    getField [(.interface none, exported)] addressable 0 =
      some ⟨.interface none, addressable, exported⟩ := rfl

end GoLean.Fmt
