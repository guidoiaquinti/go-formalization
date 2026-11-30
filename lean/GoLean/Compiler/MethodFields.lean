namespace GoLean.Compiler.MethodFields

structure View where
  storage : Nat
  capacity : Nat
  items : List Nat

abbrev Fields := Option View

def fieldsSlice (f : Fields) : Option View := f

def fieldsSet (v : View) : Fields :=
  if v.items.isEmpty then none else some v

structure MethodLists where
  direct : Fields
  all : Fields

def methods (m : MethodLists) : Option View := fieldsSlice m.direct
def allMethods (m : MethodLists) : Option View := fieldsSlice m.all
def setMethods (m : MethodLists) (v : View) : MethodLists := { m with direct := fieldsSet v }
def setAllMethods (m : MethodLists) (v : View) : MethodLists := { m with all := fieldsSet v }

theorem fieldsSlice_stored (f : Fields) : fieldsSlice f = f := rfl

theorem fieldsSet_empty (storage capacity : Nat) :
    fieldsSet ⟨storage, capacity, []⟩ = none := rfl

theorem fieldsSet_nonempty (storage capacity first : Nat) (rest : List Nat) :
    fieldsSet ⟨storage, capacity, first :: rest⟩ = some ⟨storage, capacity, first :: rest⟩ := rfl

theorem methods_direct (m : MethodLists) : methods m = m.direct := rfl
theorem allMethods_cached (m : MethodLists) : allMethods m = m.all := rfl

theorem setMethods_isolates (m : MethodLists) (v : View) :
    setMethods m v = ⟨fieldsSet v, m.all⟩ := rfl

theorem setAllMethods_isolates (m : MethodLists) (v : View) :
    setAllMethods m v = ⟨m.direct, fieldsSet v⟩ := rfl

end GoLean.Compiler.MethodFields
