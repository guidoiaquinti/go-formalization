import GoLean.Unicode.Classification
import GoLean.Unicode.Utf8.DecodeRuneInString

namespace GoLean.Go.Doc

private def lowerInitial (name : List Nat) : Bool :=
  let (rune, _) := GoLean.Unicode.Utf8.decodeRuneInString name
  GoLean.Unicode.Classification.isLower (Int.ofNat rune)

/-- Go 1.27.0, src/go/doc/example.go:721–724. A lowercase first
decoded rune determines whether the suffix is accepted. -/
def isExampleSuffix (name : List Nat) : Bool :=
  let (rune, width) := GoLean.Unicode.Utf8.decodeRuneInString name
  (0 < width) && GoLean.Unicode.Classification.isLower (Int.ofNat rune)

theorem isExampleSuffix_spec (name : List Nat) :
    isExampleSuffix name = (!name.isEmpty && lowerInitial name) := by
  cases name with
  | nil => rfl
  | cons first rest =>
    have positive : 0 < (GoLean.Unicode.Utf8.decodeRuneInString (first :: rest)).2 := by
      change 0 < GoLean.Strings.runeWidth first rest
      unfold GoLean.Strings.runeWidth
      repeat' (first | split | decide)
    change (decide (0 < (GoLean.Unicode.Utf8.decodeRuneInString (first :: rest)).2) &&
      lowerInitial (first :: rest)) = _
    simp [positive]

structure ExampleSplit where
  prefixBytes : List Nat
  suffixBytes : List Nat
  accepted : Bool

/-- Go 1.27.0, src/go/doc/example.go:710–719. The two special
indices are handled before either byte slice is taken. -/
def splitExampleName (name : List Nat) (index : Int) : Except Unit ExampleSplit :=
  if index = (name.length : Int) then .ok ⟨name, [], true⟩
  else if index = (name.length : Int) - 1 then .ok ⟨[], [], false⟩
  else if index < 0 || (name.length : Int) < index then .error ()
  else
    let suffix := name.drop (index.toNat + 1)
    .ok ⟨name.take index.toNat, suffix, isExampleSuffix suffix⟩

theorem splitExampleName_end (name : List Nat) :
    splitExampleName name name.length = .ok ⟨name, [], true⟩ := by
  simp [splitExampleName]

theorem splitExampleName_final (name : List Nat) :
    splitExampleName name ((name.length : Int) - 1) = .ok ⟨[], [], false⟩ := by
  simp [splitExampleName, show (name.length : Int) - 1 ≠ name.length by omega]

theorem splitExampleName_window (before after : List Nat) (separator : Nat)
    (nonempty : after ≠ []) :
    splitExampleName (before ++ separator :: after) before.length =
      .ok ⟨before, after, lowerInitial after⟩ := by
  have positive : 0 < after.length := List.length_pos_iff.mpr nonempty
  have less : (before.length : Int) < (before ++ separator :: after).length := by simp; omega
  have notFinal : (before.length : Int) ≠ ((before ++ separator :: after).length : Int) - 1 := by
    simp
    omega
  have drop : (before ++ separator :: after).drop (before.length + 1) = after := by
    rw [List.drop_append]
    simp
  have inBounds : ¬ ((before.length : Int) < 0 ∨
      (before ++ separator :: after).length < (before.length : Int)) := by omega
  have nonemptySuffix : after.isEmpty = false := by simpa using nonempty
  unfold splitExampleName
  rw [ite_eq_right (Int.ne_of_lt less), ite_eq_right notFinal]
  simp only [Bool.or_eq_true, decide_eq_true_eq, inBounds, ite_false, Int.toNat_natCast,
    List.take_append_length, drop, isExampleSuffix_spec, nonemptySuffix, Bool.not_false, Bool.true_and]

theorem splitExampleName_bounds (name : List Nat) (index : Int)
    (outside : index < 0 ∨ (name.length : Int) < index)
    (notFinal : index ≠ (name.length : Int) - 1) :
    splitExampleName name index = .error () := by
  have notEnd : index ≠ name.length := by omega
  rcases outside with below | above
  · simp [splitExampleName, notEnd, notFinal, below]
  · simp [splitExampleName, notEnd, notFinal, above]

end GoLean.Go.Doc
