import GoLean.Go.Doc.Comment.LineLayout
import GoLean.Strings.TrimSpace
import GoLean.Unicode.Utf8.DecodeRuneInString

namespace GoLean.Go.Doc.Comment

private abbrev Bytes := List (BitVec 8)

private def asciiDigit (b : BitVec 8) : Bool := 48 ≤ b.toNat && b.toNat ≤ 57

private def bullet (r : Nat) : Bool := r == 8226 || r == 42 || r == 43 || r == 45

private def separator (c : BitVec 8) : Bool := c == 46 || c == 41

/-- Count the leading digit bytes before the subsequent delimiter check. -/
private def decimalWidth : Bytes → Nat
  | [] => 0
  | b :: rest => if asciiDigit b then 1 + decimalWidth rest else 0

private theorem decimalWidth_spec (line : Bytes) :
    decimalWidth line = (line.takeWhile asciiDigit).length := by
  induction line with
  | nil => rfl
  | cons b rest ih =>
    cases digit : asciiDigit b <;>
      simp [decimalWidth, digit, ih, Nat.add_comm]

private def candidate (line : Bytes) : Option (Bytes × Bytes) :=
  match line with
  | [] => none
  | first :: _ =>
    let (rune, width) := Unicode.Utf8.decodeRuneInString (line.map BitVec.toNat)
    if bullet rune then some ([], line.drop width)
    else if asciiDigit first then
      let width := decimalWidth line
      match line[width]? with
      | some c => if separator c then some (line.take width, line.drop (width + 1)) else none
      | none => none
    else none

private def usableRest (rest : Bytes) : Bool :=
  indented (rest.map (fun b => UInt8.ofNat b.toNat)) &&
    !(Strings.trimSpace rest).isEmpty

/-- Go 1.27.0 src/go/doc/comment/parse.go:737–764. Trim the line,
    detect and skip a marker, and test the untrimmed remainder for
    ASCII indentation and non-whitespace content. None encodes ("", "", false). -/
def listMarker (line : Bytes) : Option (Bytes × Bytes) :=
  (candidate (Strings.trimSpace line)).filter (fun (_, rest) => usableRest rest)

/-- Go 1.27.0 src/go/doc/comment/parse.go:769–772. -/
def isList (line : Bytes) : Bool := (listMarker line).isSome

private theorem splitAtDigitRun (line : Bytes) :
    (line.takeWhile asciiDigit) ++ (line.dropWhile asciiDigit) = line := by
  induction line with
  | nil => rfl
  | cons first rest ih =>
    cases digit : asciiDigit first <;> simp [digit, ih]

private theorem candidate_decimal (line : Bytes) :
    (match line[decimalWidth line]? with
    | some c => if separator c then some (line.take (decimalWidth line), line.drop (decimalWidth line + 1)) else none
    | none => none) =
      (match line.dropWhile asciiDigit with
      | delimiter :: rest => if separator delimiter then some (line.takeWhile asciiDigit, rest) else none
      | [] => none) := by
  rw [decimalWidth_spec]
  have parts := splitAtDigitRun line
  generalize left : line.takeWhile asciiDigit = digits at *
  generalize right : line.dropWhile asciiDigit = tail at *
  rw [← parts]
  cases tail with
  | nil => simp
  | cons delim rest => simp [List.drop_append, List.drop_eq_nil_of_le (by omega : digits.length ≤ digits.length + 1)]

/-- Success consumes a decoded bullet or the entire initial ASCII digit
    run with one delimiter, then returns the raw remainder. The latter
    must start with a space or tab and contain more than whitespace. -/
theorem listMarker_spec (line num rest : Bytes) :
    listMarker line = some (num, rest) ↔
      let text := Strings.trimSpace line
      (rest.head?.map BitVec.toNat = some 32 ∨ rest.head?.map BitVec.toNat = some 9) ∧
      Strings.trimSpace rest ≠ [] ∧
      (match text with
      | [] => False
      | first :: _ =>
        let decoded := Unicode.Utf8.decodeRuneInString (text.map BitVec.toNat)
        if bullet decoded.1 then num = [] ∧ rest = text.drop decoded.2
        else
          asciiDigit first = true ∧ num = text.takeWhile asciiDigit ∧
          ∃ delim, text.dropWhile asciiDigit = delim :: rest ∧ separator delim = true) := by
  have indentation (rest : Bytes) :
      indented (rest.map (fun b => UInt8.ofNat b.toNat)) = true ↔
      rest.head?.map BitVec.toNat = some 32 ∨ rest.head?.map BitVec.toNat = some 9 := by
    rw [indented_spec]
    cases rest with
    | nil => simp
    | cons b tail =>
      have bound := b.isLt
      simp only [List.map_cons, List.head?_cons, Option.map_some, Option.some.injEq]
      constructor <;> intro h
      · rcases h with h | h <;> have n := congrArg UInt8.toNat h <;> simp at n ⊢
        · exact Or.inl (by omega)
        · exact Or.inr (by omega)
      · rcases h with h | h
        · exact Or.inl (UInt8.toNat_inj.mp (by simp [h]))
        · exact Or.inr (UInt8.toNat_inj.mp (by simp [h]))
  have usable (tail : Bytes) :
      usableRest tail = true ↔
        (tail.head?.map BitVec.toNat = some 32 ∨ tail.head?.map BitVec.toNat = some 9) ∧
        Strings.trimSpace tail ≠ [] := by
    simp only [usableRest, Bool.and_eq_true, Bool.not_eq_true', indentation]
    simp
  have filterResult (c : Option (Bytes × Bytes)) :
      c.filter (fun (_, tail) => usableRest tail) = some (num, rest) ↔
        (rest.head?.map BitVec.toNat = some 32 ∨ rest.head?.map BitVec.toNat = some 9) ∧
        Strings.trimSpace rest ≠ [] ∧ c = some (num, rest) := by
    constructor
    · intro accepted
      have eq := Option.filter_eq_some_iff.mp accepted
      obtain ⟨space, nonempty⟩ := (usable rest).mp eq.2
      exact ⟨space, nonempty, eq.1⟩
    · rintro ⟨space, nonempty, eq⟩
      exact Option.filter_eq_some_iff.mpr ⟨eq, (usable rest).mpr ⟨space, nonempty⟩⟩
  simp only [listMarker, filterResult]
  apply and_congr_right
  intro _
  apply and_congr_right
  intro _
  generalize Strings.trimSpace line = text
  cases text with
  | nil => simp [candidate]
  | cons first remaining =>
    unfold candidate
    dsimp only
    rw [candidate_decimal]
    by_cases marks : bullet (Unicode.Utf8.decodeRuneInString ((first :: remaining).map BitVec.toNat)).1 = true
    · simp only [marks, ite_true, Option.some.injEq, Prod.mk.injEq]
      exact ⟨fun ⟨h, k⟩ => ⟨h.symm, k.symm⟩, fun ⟨h, k⟩ => ⟨h.symm, k.symm⟩⟩
    · simp only [marks, Bool.false_eq_true, ite_false]
      by_cases digit : asciiDigit first = true
      · simp only [digit, ite_true, true_and]
        cases cut : (first :: remaining).dropWhile asciiDigit with
        | nil => simp
        | cons d tail =>
          by_cases valid : separator d = true
          · simp only [valid, ite_true, Option.some.injEq, Prod.mk.injEq, List.cons.injEq]
            constructor
            · rintro ⟨rfl, rfl⟩
              exact ⟨rfl, d, ⟨rfl, rfl⟩, valid⟩
            · rintro ⟨rfl, delimiter, ⟨rfl, rfl⟩, _⟩
              exact ⟨rfl, rfl⟩
          · simp only [valid, ite_false, reduceCtorEq, List.cons.injEq, false_iff]
            rintro ⟨_, delimiter, ⟨rfl, _⟩, h⟩
            exact valid h
      · simp [digit]

theorem isList_spec (line : Bytes) :
    isList line = true ↔ ∃ num rest, listMarker line = some (num, rest) := by
  cases parsed : listMarker line with
  | none => simp [isList, parsed]
  | some pair =>
    obtain ⟨num, rest⟩ := pair
    simp [isList, parsed]

end GoLean.Go.Doc.Comment
