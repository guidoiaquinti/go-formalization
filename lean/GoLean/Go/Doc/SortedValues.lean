import GoLean.Go.Doc.SortingName
import GoLean.Slices.PublicSort
import Init.Data.List.Lex

namespace GoLean.Go.Doc

structure SortedValueDecl where
  token : Int
  specs : List SortingSpec

structure SortedValueCell where
  identity : Nat
  declaration : Option SortedValueDecl
  order : Int

instance : Inhabited SortedValueCell := ⟨⟨0, none, 0⟩⟩

structure SortedValueSlice where
  capacity : Nat
  values : List SortedValueCell

private def collectToken (token : Int) :
    List (Option SortedValueCell) → Except Unit (List SortedValueCell)
  | [] => .ok []
  | none :: _ => .error ()
  | some cell :: rest => do
    let some decl := cell.declaration | throw ()
    let collected ← collectToken token rest
    return if decl.token == token then cell :: collected else collected

private def compareCells (a b : SortedValueCell) : Except Unit Int := do
  let first ← sortingName (a.declaration.map SortedValueDecl.specs)
  let second ← sortingName (b.declaration.map SortedValueDecl.specs)
  if first < second then return -1
  if second < first then return 1
  return if a.order < b.order then -1 else if b.order < a.order then 1 else 0

private def sortPicked (width capacity : Nat) (cells : List SortedValueCell) :
    Except Unit SortedValueSlice :=
  let sorted := GoLean.Slices.sliceSortFunc width (some cells) (some (fun _ => compareCells))
  if sorted.failure.isSome then .error ()
  else .ok ⟨capacity, sorted.values.getD []⟩

/-- Go 1.27.0, src/go/doc/reader.go:841–861. The result is a nonnil
    slice with capacity equal to the input length and zero-valued spare
    slots. Only comparisons evaluate sortingName, so a malformed key in
    a single retained element need not panic. -/
def sortedValues (width : Nat) (cells : List (Option SortedValueCell)) (token : Int) :
    Except Unit SortedValueSlice := do
  let kept ← collectToken token cells
  sortPicked width cells.length kept

private def tokenKey (cell : Option SortedValueCell) : Except Unit (Int × SortedValueCell) := do
  let some cell := cell | throw ()
  let some decl := cell.declaration | throw ()
  return (decl.token, cell)

private theorem collectToken_spec (token : Int) (cells : List (Option SortedValueCell)) :
    collectToken token cells = (cells.mapM tokenKey).map
      (fun entries => (entries.filter (fun entry => entry.1 == token)).map Prod.snd) := by
  induction cells with
  | nil => rfl
  | cons cell rest ih =>
    cases cell with
    | none => rfl
    | some cell =>
      cases found : cell.declaration with
      | none => simp [collectToken, tokenKey, found]; rfl
      | some decl =>
        cases checked : rest.mapM tokenKey with
        | error error => cases error; simp [collectToken, tokenKey, found, ih, checked]; rfl
        | ok entries =>
          by_cases equal : decl.token = token <;>
            simp [collectToken, tokenKey, found, ih, checked, equal, Functor.map, Except.map]

/-- Selection checks every declaration pointer before any sort and keeps
    exactly those with the requested token, in encounter order. The
    pinned SortFunc sees that fresh, compact prefix and the exact comparator. -/
theorem sortedValues_spec (width : Nat) (cells : List (Option SortedValueCell)) (token : Int) :
    sortedValues width cells token =
      (cells.mapM tokenKey).bind (fun entries =>
        sortPicked width cells.length
          ((entries.filter (fun entry => entry.1 == token)).map Prod.snd)) := by
  unfold sortedValues
  rw [collectToken_spec]
  cases cells.mapM tokenKey <;> rfl

theorem sortedValues_empty (width : Nat) (token : Int) :
    sortedValues width [] token = .ok ⟨0, []⟩ := rfl

theorem sortedValues_single (width : Nat) (cell : SortedValueCell) (decl : SortedValueDecl)
    (present : cell.declaration = some decl) :
    sortedValues width [some cell] decl.token = .ok ⟨1, [cell]⟩ := by
  simp only [sortedValues, collectToken, present, beq_self_eq_true, ite_true]
  rfl

end GoLean.Go.Doc
