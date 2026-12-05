namespace GoLean.Go.Doc.Comment

private def horizontal (b : UInt8) : Bool := b == 32 || b == 9

/-- Go 1.27.0, go/doc/comment/parse.go:498. -/
def indented : List UInt8 → Bool
  | [] => false
  | first :: _ => horizontal first

/-- Go 1.27.0, go/doc/comment/parse.go:558. -/
def leadingSpace : List UInt8 → List UInt8
  | [] => []
  | first :: rest =>
    if horizontal first then first :: leadingSpace rest else []

private def trimRev : List UInt8 → List UInt8
  | [] => []
  | first :: rest => if horizontal first then trimRev rest else first :: rest

/-- Go 1.27.0, go/doc/comment/text.go:68. An absent buffer panics. -/
def writeNL (available : Option (List UInt8)) : Option (List UInt8) :=
  available.map fun content => (trimRev content.reverse).reverse ++ [10]

/-- Go 1.27.0, go/doc/comment/text.go:331. None denotes the empty-input panic. -/
def wrapPenalty (text : List UInt8) : Option Nat :=
  text.getLast?.map fun last =>
    if last == 46 || last == 44 || last == 58 || last == 59 then 0 else 64

theorem indented_spec (text : List UInt8) :
    indented text = true ↔ text.head? = some 32 ∨ text.head? = some 9 := by
  cases text <;> simp [indented, horizontal]

theorem leadingSpace_spec (text : List UInt8) :
    leadingSpace text = text.takeWhile (fun b => b == 32 || b == 9) := by
  induction text with
  | nil => rfl
  | cons first rest ih =>
    simp [leadingSpace, horizontal, List.takeWhile_cons, ih]

private theorem trimRev_spec (reversed : List UInt8) :
    trimRev reversed = reversed.dropWhile (fun b => b == 32 || b == 9) := by
  induction reversed with
  | nil => rfl
  | cons first rest ih =>
    simp [trimRev, horizontal, List.dropWhile_cons, ih]

theorem writeNL_spec (available : Option (List UInt8)) :
    writeNL available =
      available.map (fun content =>
        (content.reverse.dropWhile (fun b => b == 32 || b == 9)).reverse ++ [10]) := by
  simp [writeNL, trimRev_spec]

theorem wrapPenalty_spec (text : List UInt8) :
    wrapPenalty text =
      match text.getLast? with
      | none => none
      | some byte => some (if byte ∈ ([44, 46, 58, 59] : List UInt8) then 0 else 64) := by
  cases h : text.getLast? with
  | none => simp [wrapPenalty, h]
  | some byte =>
    simp [wrapPenalty, h, or_assoc, or_comm]

end GoLean.Go.Doc.Comment
