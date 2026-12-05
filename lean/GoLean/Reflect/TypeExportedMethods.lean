namespace GoLean.Reflect.TypeExportedMethods

structure MethodSlice where
  capacity : Nat
  entries : List Nat

/-- Go 1.27.0, src/reflect/type.go:628–634 and internal/abi.UncommonType.ExportedMethods.
The uncommon table contains opaque method-entry identities. For genuine descriptors,
the exported count does not exceed the table length. -/
def exportedMethods (uncommon : Option (List Nat)) (count : Nat) : Option MethodSlice :=
  match uncommon with
  | none => none
  | some methods =>
    if count == 0 then none else some ⟨count, methods.take count⟩

theorem exportedMethods_absent (count : Nat) :
    exportedMethods none count = none := rfl

theorem exportedMethods_zero (table : List Nat) :
    exportedMethods (some table) 0 = none := rfl

theorem exportedMethods_prefix (table : List Nat) (count : Nat) (positive : count ≠ 0) :
    exportedMethods (some table) count = some ⟨count, table.take count⟩ := by
  simp [exportedMethods, positive]

theorem exportedMethods_clipped (table : List Nat) (count : Nat) (positive : count ≠ 0)
    (bound : count ≤ table.length) :
    (exportedMethods (some table) count).map (fun slice => (slice.entries.length, slice.capacity)) =
      some (count, count) := by
  simp [exportedMethods_prefix table count positive, List.length_take, Nat.min_eq_left bound]

end GoLean.Reflect.TypeExportedMethods
