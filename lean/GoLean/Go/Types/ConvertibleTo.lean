import GoLean.Go.Types.AssignableTo

namespace GoLean.Go.Types.ConvertibleTo

inductive Kind where
  | other | integer | float | complex | string | textSlice | unsafePointer
  | pointer | uintptr | slice | array | arrayPointer
  deriving DecidableEq, BEq

private def Kind.realNumeric : Kind → Bool
  | .integer | .float | .uintptr => true
  | _ => false

private def Kind.pointerOrUintptr : Kind → Bool
  | .pointer | .arrayPointer | .uintptr => true
  | _ => false

structure View where
  assignment : AssignableTo.View
  withoutTags : Nat
  unnamedPointerBase : Option Nat
  kind : Kind
  element : Nat

/-- Go 1.27.0 src/go/types/api_predicates.go:44–47 and conversions.go.
For non-generic typed operands, the view supplies identities with and without
tags, plus underlying categories and element identities. -/
def convertibleTo (src dst : View) : Bool :=
  if AssignableTo.assignableTo src.assignment dst.assignment then true
  else if src.withoutTags == dst.withoutTags then true
  else if (match src.unnamedPointerBase, dst.unnamedPointerBase with
    | some a, some b => a == b
    | _, _ => false) then true
  else if src.kind.realNumeric && dst.kind.realNumeric then true
  else if src.kind == .complex && dst.kind == .complex then true
  else if (src.kind == .integer || src.kind == .uintptr || src.kind == .textSlice) &&
    dst.kind == .string then true
  else if src.kind == .string && dst.kind == .textSlice then true
  else if dst.kind == .unsafePointer && src.kind.pointerOrUintptr then true
  else if src.kind == .unsafePointer && dst.kind.pointerOrUintptr then true
  else (src.kind == .textSlice || src.kind == .slice) &&
    (dst.kind == .array || dst.kind == .arrayPointer) && src.element == dst.element

theorem convertibleTo_of_assignable (src dst : View)
    (assignable : AssignableTo.assignableTo src.assignment dst.assignment = true) :
    convertibleTo src dst = true := by
  simp [convertibleTo, assignable]

theorem convertibleTo_ignoreTags (src dst : View) (same : src.withoutTags = dst.withoutTags) :
    convertibleTo src dst = true := by
  cases h : AssignableTo.assignableTo src.assignment dst.assignment <;>
    simp [convertibleTo, h, same]

end GoLean.Go.Types.ConvertibleTo
