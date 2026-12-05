import GoLean.Go.Doc.FilterExprList

namespace GoLean.Go.Doc

structure CompositeFilterInput where
  elements : Option (List FilterExprCell)
  length : Nat
  incomplete : Bool

structure CompositeFilterResult where
  panicked : Bool
  elements : Option (List Nat)
  length : Option Nat
  incomplete : Option Bool
  calls : List (List Nat)
  delegates : List Nat

/-- Go 1.27.0, src/go/doc/exports.go:29–35. The element-list helper
    compacts backing storage first. Change the literal's slice header
    and incomplete flag only after the helper returns successfully. -/
def filterCompositeLit (lit : Option CompositeFilterInput) (callback exported : Bool)
    (delegate : FilterComposite) : CompositeFilterResult :=
  match lit with
  | none => ⟨true, none, none, none, [], []⟩
  | some lit =>
    let filtered := filterExprList lit.elements lit.length callback exported delegate
    match filtered.length with
    | none => ⟨true, filtered.backing, some lit.length, some lit.incomplete,
        filtered.calls, filtered.delegates⟩
    | some length => ⟨false, filtered.backing, some length,
        some (lit.incomplete || length < lit.length), filtered.calls, filtered.delegates⟩

theorem filterCompositeLit_success (lit : CompositeFilterInput) (callback exported : Bool)
    (delegate : FilterComposite) (length : Nat)
    (success : (filterExprList lit.elements lit.length callback exported delegate).length =
      some length) :
    let filtered := filterExprList lit.elements lit.length callback exported delegate
    filterCompositeLit (some lit) callback exported delegate =
      ⟨false, filtered.backing, some length, some (lit.incomplete || length < lit.length),
        filtered.calls, filtered.delegates⟩ := by
  simp [filterCompositeLit, success]

theorem filterCompositeLit_failure (lit : CompositeFilterInput) (callback exported : Bool)
    (delegate : FilterComposite)
    (failed : (filterExprList lit.elements lit.length callback exported delegate).length = none) :
    let filtered := filterExprList lit.elements lit.length callback exported delegate
    filterCompositeLit (some lit) callback exported delegate =
      ⟨true, filtered.backing, some lit.length, some lit.incomplete, filtered.calls, filtered.delegates⟩ := by
  simp [filterCompositeLit, failed]

theorem filterCompositeLit_rejected (identity composite : Nat) (name : List Nat)
    (exported incomplete : Bool) (delegate : FilterComposite) :
    filterCompositeLit (some ⟨some [⟨identity, some (.ident ⟨name, some false⟩), some composite⟩],
        1, incomplete⟩) true exported delegate =
      ⟨false, some [identity], some 0, some true, [name], []⟩ := by
  simp [filterCompositeLit, filterExprList_rejected]

theorem filterCompositeLit_nil (callback exported : Bool) (delegate : FilterComposite) :
    filterCompositeLit none callback exported delegate = ⟨true, none, none, none, [], []⟩ := rfl

end GoLean.Go.Doc
