namespace GoLean.Go.Doc.Comment

-- Go 1.27.0, src/go/doc/comment/parse.go:89–103.
-- A present count describes a list item. A missing count represents a nil item.
private def blankBetweenItems : List (Option Nat) → Option Bool
  | [] => some false
  | none :: _ => none
  | some count :: rest => if count != 1 then some true else blankBetweenItems rest

/-- A missing list represents a nil receiver. A missing result represents a panic. -/
def listBlankBetween (force : Bool) (items : Option (List (Option Nat))) : Option Bool :=
  match items with
  | none => none
  | some counts => if force then some true else blankBetweenItems counts

-- Go 1.27.0, src/go/doc/comment/parse.go:79–81.
def listBlankBefore (before between : Bool) (items : Option (List (Option Nat))) :
    Option Bool :=
  match items with
  | none => none
  | some counts =>
    if before then some true else listBlankBetween between (some counts)

private def spacingFromFirstItem (items : List (Option Nat)) : Option Bool :=
  match (items.dropWhile (· == some 1)).head? with
  | none => some false
  | some none => none
  | some (some _) => some true

private theorem blankBetweenItems_eq (items : List (Option Nat)) :
    blankBetweenItems items = spacingFromFirstItem items := by
  induction items with
  | nil => rfl
  | cons item rest ih =>
    cases item with
    | none => rfl
    | some count =>
      by_cases h : count = 1
      · subst count
        simpa [blankBetweenItems, spacingFromFirstItem, List.dropWhile] using ih
      · have notOne : (count == 1) = false := Bool.eq_false_iff.mpr (fun equal => h (beq_iff_eq.mp equal))
        simp [blankBetweenItems, spacingFromFirstItem, List.dropWhile, h, notOne]

theorem listBlankBetween_nil (force : Bool) :
    listBlankBetween force none = none := rfl

theorem listBlankBetween_result (force : Bool) (items : List (Option Nat)) :
    listBlankBetween force (some items) =
      if force then some true else spacingFromFirstItem items := by
  simp [listBlankBetween, blankBetweenItems_eq]

theorem listBlankBefore_nil (before between : Bool) :
    listBlankBefore before between none = none := rfl

theorem listBlankBefore_result (before between : Bool) (items : List (Option Nat)) :
    listBlankBefore before between (some items) =
      if before || between then some true else spacingFromFirstItem items := by
  cases before <;> cases between <;> simp [listBlankBefore, listBlankBetween_result]

end GoLean.Go.Doc.Comment
