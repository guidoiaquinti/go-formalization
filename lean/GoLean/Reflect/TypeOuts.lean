import GoLean.Reflect.TypeIns

namespace GoLean.Reflect.TypeOuts

open GoLean.Reflect.TypeIns (Descriptor typeIns typeIns_restart)

/-- The function case uses the same restartable traversal as Ins,
over the original list of result descriptors. -/
def typeOuts (descriptor : Descriptor) (scripts : List (List Bool)) :
    Except String (List (List Nat)) :=
  match descriptor with
  | .function outputs => typeIns (.function outputs) scripts
  | .other name => .error ("reflect: Outs of non-func type " ++ name)

theorem typeOuts_restart (outputs : List Nat) (scripts : List (List Bool)) :
    typeOuts (.function outputs) scripts = .ok (scripts.map fun decisions =>
      let leading := (decisions.takeWhile id).length
      if leading = decisions.length then outputs else outputs.take (leading + 1)) := by
  exact typeIns_restart outputs scripts

theorem typeOuts_eager_panic (name : String) (scripts : List (List Bool)) :
    typeOuts (.other name) scripts = .error ("reflect: Outs of non-func type " ++ name) := rfl

end GoLean.Reflect.TypeOuts
