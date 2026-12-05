import GoLean.Go.Types.OperandString

namespace GoLean.Go.Types.QualifiedOperandString

open GoLean.Go.Types.OperandString (Operand TypeView)

/-- Parts written by TypeString and WriteType when a qualifier is supplied.
The mode label, expression spelling, and semantic type description are
independent of this projection. -/
structure QualifiedText where
  typ : String
  bound : String

private def projected (view : TypeView) (qualified : QualifiedText) : TypeView :=
  match view with
  | .typed _ desc _ emptySet => .typed qualified.typ desc qualified.bound emptySet
  | other => other

/-- Go 1.27.0, go/types/operand.go:129–246, branch for go/types. The
delegated printers are represented by their qualified text. -/
def render (receiver : Option Operand) (qualified : Option QualifiedText) :
    Except Unit String :=
  let input := match qualified with
    | none => receiver
    | some text => receiver.map fun x => { x with typeView := projected x.typeView text }
  OperandString.render input

theorem defaultQualifier (receiver : Option Operand) :
    render receiver none = OperandString.render receiver := rfl

theorem nilReceiver (qualified : Option QualifiedText) :
    render none qualified = .error () := by
  cases qualified <;> rfl

theorem qualifiedTypeProjection (x : Operand) (qualified : QualifiedText)
    (typ desc bound : String) (emptySet : Bool)
    (typed : x.typeView = .typed typ desc bound emptySet) :
    render (some x) (some qualified) =
      OperandString.render (some ⟨x.mode, x.canonicalUntypedNil, x.expression,
        x.builtinName, x.constantText, .typed qualified.typ desc qualified.bound emptySet⟩) := by
  cases x
  simp_all [render, projected]

theorem nonTypedProjection (x : Operand) (qualified : QualifiedText)
    (nonTyped : ∀ typ desc bound emptySet, x.typeView ≠ .typed typ desc bound emptySet) :
    render (some x) (some qualified) = OperandString.render (some x) := by
  cases x
  rename_i mode canonical expression builtin value view
  cases view with
  | typed typ desc bound emptySet => exact (nonTyped typ desc bound emptySet rfl).elim
  | missing | untyped | invalid => rfl

end GoLean.Go.Types.QualifiedOperandString
