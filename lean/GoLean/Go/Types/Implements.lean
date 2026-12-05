import GoLean.Go.Types.TermAlgebra

namespace GoLean.Go.Types.Implements

open GoLean.Go.Types.TermAlgebra

structure InterfaceView where
  methods : List Nat
  terms : Option (List TermAlgebra.Set)
  comparable : Bool

structure Source where
  valid : Bool
  invalidPointerBase : Bool
  typ : TypeView
  methods : List Nat
  iface : Option InterfaceView
  strictlyComparable : Bool

/-- The shared Checker.implements path in Go 1.27.0 instantiate.go.
Views contain resolved methods, normalized terms, and comparability facts. -/
private def checkImplements (src : Source) (dst : InterfaceView) (constraint specComparable : Bool) : Bool :=
  if !src.valid then true
  else if src.invalidPointerBase then true
  else if dst.methods.isEmpty && dst.terms.isNone && !dst.comparable then true
  else if src.iface.any (fun i => i.terms.any List.isEmpty) then true
  else if dst.terms.any List.isEmpty then false
  else if !(dst.methods.all (fun m => src.methods.contains m)) then false
  else
    let termsMatch := match dst.terms with
      | none => true
      | some allowed =>
        match src.iface with
        | none => allowed.any (fun t => includes t src.typ)
        | some i => i.terms.any fun ts => ts.all (fun t => allowed.any (subsetOf t))
    termsMatch && (!dst.comparable || src.strictlyComparable || (constraint && specComparable))

/-- Go 1.27.0 src/go/types/api_predicates.go:53–63. -/
def implements (src : Source) (dst : InterfaceView) : Bool :=
  if dst.methods.isEmpty && dst.terms.isNone && !dst.comparable then true
  else if !src.valid then false
  else checkImplements src dst false false

/-- Go 1.27.0 src/go/types/api_predicates.go:70–72. A nil checker
permits the Go 1.20 comparability exception. -/
def satisfies (src : Source) (dst : InterfaceView) (specComparable : Bool) : Bool :=
  checkImplements src dst true specComparable

theorem satisfies_invalid (src : Source) (dst : InterfaceView) (specComparable : Bool) :
    satisfies {src with valid := false} dst specComparable = true := rfl

theorem satisfies_comparable (src : Source) (concrete : src.iface = none) :
    satisfies src ⟨[], none, true⟩ true = true := by
  by_cases valid : src.valid <;>
    by_cases pointer : src.invalidPointerBase <;>
    simp [satisfies, checkImplements, concrete, valid, pointer]

theorem implements_empty (src : Source) :
    implements src ⟨[], none, false⟩ = true := rfl

theorem implements_invalid (src : Source) (method : Nat) :
    implements {src with valid := false} ⟨[method], none, false⟩ = false := rfl

end GoLean.Go.Types.Implements
