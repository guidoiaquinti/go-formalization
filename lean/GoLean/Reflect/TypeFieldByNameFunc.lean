import GoLean.Reflect.StructFieldByNameFunc

namespace GoLean.Reflect.TypeFieldByNameFunc

open GoLean.Reflect.VisibleFields (Field Candidate)
open GoLean.Reflect.StructFieldByNameFunc (structFieldByNameFunc)

inductive Descriptor where
  | struct (nodes : Array (List Field))
  | other (name : String)

/-- Go 1.27.0, src/reflect/type.go:796–802. Check receiver kind first,
then delegate. A nil callback panics on the first direct field, if any. -/
def typeFieldByNameFunc (descriptor : Descriptor) (predicate : Option (Nat → Bool)) :
    Except String (Option Candidate) :=
  match descriptor with
  | .other name => .error ("reflect: FieldByNameFunc of non-struct type " ++ name)
  | .struct nodes =>
    match predicate with
    | some matchName => .ok (structFieldByNameFunc nodes matchName)
    | none =>
      if (nodes[0]?.getD []).isEmpty then .ok none else .error "nil callback panic"

theorem typeFieldByNameFunc_kind_first (name : String) (predicate : Option (Nat → Bool)) :
    typeFieldByNameFunc (.other name) predicate =
      .error ("reflect: FieldByNameFunc of non-struct type " ++ name) := rfl

theorem typeFieldByNameFunc_struct (nodes : Array (List Field)) (predicate : Nat → Bool) :
    typeFieldByNameFunc (.struct nodes) (some predicate) = .ok (structFieldByNameFunc nodes predicate) := rfl

theorem typeFieldByNameFunc_nil_empty (nodes : Array (List Field)) (empty : nodes[0]?.getD [] = []) :
    typeFieldByNameFunc (.struct nodes) none = .ok none := by
  simp [typeFieldByNameFunc, empty]

theorem typeFieldByNameFunc_nil_nonempty (nodes : Array (List Field)) (first : Field) (rest : List Field)
    (nonempty : nodes[0]?.getD [] = first :: rest) :
    typeFieldByNameFunc (.struct nodes) none = .error "nil callback panic" := by
  simp [typeFieldByNameFunc, nonempty]

end GoLean.Reflect.TypeFieldByNameFunc
