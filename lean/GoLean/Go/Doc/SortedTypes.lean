import GoLean.Go.Doc.SortedValues
import GoLean.Go.Doc.SortedFuncs
import Init.Data.List.Sort.Lemmas

namespace GoLean.Go.Doc

structure NamedTypeEntry where
  identity : Nat
  doc : List Nat
  name : List Nat
  declIdentity : Option Nat
  values : List (Option SortedValueCell)
  funcs : List (Option SortedFuncEntry)
  methods : List (Option SortedFuncEntry)

structure SortedTypeEntry where
  identity : Nat
  doc : List Nat
  name : List Nat
  declIdentity : Option Nat
  consts : SortedValueSlice
  vars : SortedValueSlice
  funcs : Nat × List SortedFuncEntry
  methods : Nat × List SortedFuncEntry

structure SortedTypeSlice where
  capacity : Nat
  values : List SortedTypeEntry

private def collectType (width : Nat) (allMethods : Bool) :
    Option NamedTypeEntry → Except Unit SortedTypeEntry
  | none => .error ()
  | some entry => do
    let consts ← sortedValues width entry.values 64
    let vars ← sortedValues width entry.values 85
    let funcs ← sortedFuncs entry.funcs true
    let methods ← sortedFuncs entry.methods allMethods
    return ⟨entry.identity, entry.doc, entry.name, entry.declIdentity, consts, vars, funcs, methods⟩

private def typeLE (a b : SortedTypeEntry) : Bool := decide (a.name ≤ b.name)

/-- Go 1.27.0, src/go/doc/reader.go:863–884. The input is an enumeration
    of named type values, independent of map keys. The output is a nonnil
    slice with one freshly constructed record per entry. Equal-name
    order is projected out for the outer types and for sortedFuncs. -/
def sortedTypes (width : Nat) (entries : List (Option NamedTypeEntry)) (allMethods : Bool) :
    Except Unit SortedTypeSlice := do
  let values ← entries.mapM (collectType width allMethods)
  return ⟨entries.length, values.mergeSort typeLE⟩

theorem sortedTypes_spec (width : Nat) (entries : List (Option NamedTypeEntry)) (allMethods : Bool)
    (collected : List SortedTypeEntry)
    (built : entries.mapM (collectType width allMethods) = .ok collected) :
    ∃ values, sortedTypes width entries allMethods = .ok ⟨entries.length, values⟩ ∧
      values.Perm collected ∧ values.Pairwise (fun a b => a.name ≤ b.name) := by
  refine ⟨collected.mergeSort typeLE, ?_, List.mergeSort_perm _ _, ?_⟩
  · simp only [sortedTypes, built]; rfl
  · have ordered := List.pairwise_mergeSort (le := typeLE)
      (fun a b c ab bc =>
        decide_eq_true (List.le_trans (of_decide_eq_true ab) (of_decide_eq_true bc)))
      (fun a b => by
        rcases List.le_total a.name b.name with less | greater
        · simp [typeLE, less]
        · simp [typeLE, greater]) collected
    simpa [typeLE] using ordered

/-- A singleton copies metadata verbatim, delegates constants and
    variables separately, always includes factories, and applies the
    caller's promoted-method flag only to methods. -/
theorem sortedTypes_single (width : Nat) (entry : NamedTypeEntry) (allMethods : Bool) :
    sortedTypes width [some entry] allMethods = (do
      let consts ← sortedValues width entry.values 64
      let vars ← sortedValues width entry.values 85
      let funcs ← sortedFuncs entry.funcs true
      let methods ← sortedFuncs entry.methods allMethods
      return ⟨1, [⟨entry.identity, entry.doc, entry.name, entry.declIdentity,
        consts, vars, funcs, methods⟩]⟩) := by
  simp only [sortedTypes, List.mapM_cons, List.mapM_nil, collectType]
  cases sortedValues width entry.values 64 <;> cases sortedValues width entry.values 85 <;>
    cases sortedFuncs entry.funcs true <;> cases sortedFuncs entry.methods allMethods <;>
    simp [Bind.bind, Pure.pure, Except.bind, Except.pure]

theorem sortedTypes_empty (width : Nat) (allMethods : Bool) :
    sortedTypes width [] allMethods = .ok ⟨0, []⟩ := by
  simp [sortedTypes, Bind.bind, Pure.pure, Except.bind, Except.pure]

end GoLean.Go.Doc
