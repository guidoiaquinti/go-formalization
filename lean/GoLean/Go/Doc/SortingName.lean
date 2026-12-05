namespace GoLean.Go.Doc

inductive SortingSpec where
  | other
  | nilValue
  | value (names : List (Option (List Nat)))

/-- Go 1.27.0, src/go/doc/reader.go:832–839. Only a singleton value
spec reads an identifier name. The optional list represents the
declaration pointer, and a missing identifier models a nil pointer. -/
def sortingName : Option (List SortingSpec) → Except Unit (List Nat)
  | none => .error ()
  | some [.nilValue] => .error ()
  | some [.value []] => .error ()
  | some [.value (none :: _)] => .error ()
  | some [.value (some name :: _)] => .ok name
  | some _ => .ok []

theorem sortingName_first (name : List Nat) (later : List (Option (List Nat))) :
    sortingName (some [.value (some name :: later)]) = .ok name := rfl

theorem sortingName_noValue (specs : List SortingSpec) (count : specs.length ≠ 1) :
    sortingName (some specs) = .ok [] := by
  cases specs with
  | nil => rfl
  | cons spec rest => cases rest <;> simp_all [sortingName]

theorem sortingName_other : sortingName (some [.other]) = .ok [] := rfl

theorem sortingName_panics (later : List (Option (List Nat))) :
    sortingName none = .error () ∧
    sortingName (some [.nilValue]) = .error () ∧
    sortingName (some [.value []]) = .error () ∧
    sortingName (some [.value (none :: later)]) = .error () := ⟨rfl, rfl, rfl, rfl⟩

end GoLean.Go.Doc
