import Init.Data.List.Lex

namespace GoLean.Go.Types.CompareFunc

structure FunctionView where
  identity : Nat
  exported : Bool
  name : List Nat
  packagePath : List Nat

private def compareText (a b : List Nat) : Int :=
  if a = b then 0 else if a.lex b then -1 else 1

private theorem compareText_order (a b : List Nat) :
    compareText a b = (if a = b then 0 else if a < b then -1 else 1) := by
  have lex : a.lex b = decide (a < b) := Bool.eq_iff_iff.mpr (by simp)
  simp [compareText, lex]

/-- Go 1.27.0, go/types/typeset.go:351–353 and object.go:169–201.
Function pointers are projected to their embedded objects. Export
status, name bytes and package path determine order after identity. -/
def compareFunc (left right : Option FunctionView) : Option Int :=
  match left, right with
  | some a, some b =>
    some (if a.identity = b.identity then 0
      else if a.exported != b.exported then if a.exported then -1 else 1
      else if a.name ≠ b.name then compareText a.name b.name
      else if a.exported then 0 else compareText a.packagePath b.packagePath)
  | _, _ => none

theorem compareFunc_nil_left (right : Option FunctionView) :
    compareFunc none right = none := by cases right <;> rfl

theorem compareFunc_nil_right (left : Option FunctionView) :
    compareFunc left none = none := by cases left <;> rfl

theorem compareFunc_same (a b : FunctionView) (same : a.identity = b.identity) :
    compareFunc (some a) (some b) = some 0 := by
  simp [compareFunc, same]

theorem compareFunc_order (a b : FunctionView) (distinct : a.identity ≠ b.identity) :
    compareFunc (some a) (some b) = some (
      if a.exported = true ∧ b.exported = false then -1
      else if a.exported = false ∧ b.exported = true then 1
      else if a.name ≠ b.name then if a.name < b.name then -1 else 1
      else if a.exported then 0
      else if a.packagePath = b.packagePath then 0
      else if a.packagePath < b.packagePath then -1 else 1) := by
  by_cases sameName : a.name = b.name <;>
    cases h₁ : a.exported <;> cases h₂ : b.exported <;>
    simp [compareFunc, distinct, h₁, h₂, sameName, compareText_order]

end GoLean.Go.Types.CompareFunc
