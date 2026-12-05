import GoLean.Go.Doc.LastComment

namespace GoLean.Go.Doc

private abbrev Bytes := List Nat

structure ExampleOutputComment where
  span : CommentSpan
  text : Except Unit Bytes

structure ExampleOutputResult where
  output : Bytes
  unordered : Bool
  recognized : Bool

private def patternSpace (byte : Nat) : Bool := (9 ≤ byte && byte ≤ 13) || byte == 32

private def lowerASCII (byte : Nat) : Nat :=
  if 65 ≤ byte && byte ≤ 90 then byte + 32 else byte

private def outputMarker : Bytes := [111, 117, 116, 112, 117, 116, 58]
private def unorderedMarker : Bytes := [117, 110, 111, 114, 100, 101, 114, 101, 100, 32] ++ outputMarker

private def outputTail (line : Bytes) (consumed : Nat) : Bytes :=
  match (line.drop consumed).dropWhile (· == 32) with
  | 10 :: remaining => remaining
  | unchanged => unchanged

private def parseOutput (text : Bytes) : ExampleOutputResult :=
  let line := text.dropWhile patternSpace
  let folded := line.map lowerASCII
  if unorderedMarker.isPrefixOf folded then ⟨outputTail line unorderedMarker.length, true, true⟩
  else if outputMarker.isPrefixOf folded then ⟨outputTail line outputMarker.length, false, true⟩
  else ⟨[], false, false⟩

/-- Go 1.27.0, src/go/doc/example.go:116–136. Evaluate the projected
    Text only for the selected last comment. The literal letters in
    the regex have only ASCII simple-fold partners, and its POSIX
    whitespace is 0x09–0x0d or 0x20. -/
def exampleOutput (block : Option CommentSpan) (comments : List ExampleOutputComment) :
    Except Unit ExampleOutputResult :=
  match (lastComment block (comments.map ExampleOutputComment.span)).bind (comments[·]?) with
  | none => .ok ⟨[], false, false⟩
  | some selected => selected.text.map parseOutput

private def markerResult (text : Bytes) : ExampleOutputResult :=
  let line := text.dropWhile patternSpace
  let folded := line.map lowerASCII
  let marker := if outputMarker.isPrefixOf folded then some (outputMarker, false)
    else if unorderedMarker.isPrefixOf folded then some (unorderedMarker, true) else none
  match marker with
  | none => ⟨[], false, false⟩
  | some (prefixBytes, unordered) =>
    let tail := (line.drop prefixBytes.length).dropWhile (· == 32)
    ⟨if tail.head? == some 10 then tail.drop 1 else tail, unordered, true⟩

private theorem outputTail_spec (line : Bytes) (consumed : Nat) :
    outputTail line consumed =
      let tail := (line.drop consumed).dropWhile (· == 32)
      if tail.head? == some 10 then tail.drop 1 else tail := by
  unfold outputTail
  cases (line.drop consumed).dropWhile (· == 32) with
  | nil => rfl
  | cons byte rest => by_cases h : byte = 10 <;> simp [h]

private theorem parseOutput_spec (text : Bytes) : parseOutput text = markerResult text := by
  have disjoint (bytes : Bytes) :
      ¬ (outputMarker.isPrefixOf bytes = true ∧ unorderedMarker.isPrefixOf bytes = true) := by
    cases bytes with
    | nil => decide
    | cons hd tail =>
      change ¬ (((111 == hd) && ([117, 116, 112, 117, 116, 58] : Bytes).isPrefixOf tail) = true ∧
        ((117 == hd) && ([110, 111, 114, 100, 101, 114, 101, 100, 32] ++ outputMarker).isPrefixOf tail) = true)
      simp only [Bool.and_eq_true, beq_iff_eq]
      omega
  simp only [parseOutput, markerResult]
  generalize List.map lowerASCII (List.dropWhile patternSpace text) = folded
  cases ordered : outputMarker.isPrefixOf folded <;>
    cases unordered : unorderedMarker.isPrefixOf folded <;>
    simp only [Bool.false_eq_true, ↓reduceIte, outputTail_spec]
  exact (disjoint folded ⟨ordered, unordered⟩).elim

/-- Only the last reachable body comment is parsed. The original suffix
    is preserved after leading ASCII spaces and at most one LF. -/
theorem exampleOutput_selected (block : Option CommentSpan) (comments : List ExampleOutputComment)
    (position : Nat) (comment : ExampleOutputComment)
    (chosen : lastComment block (comments.map ExampleOutputComment.span) = some position)
    (atIndex : comments[position]? = some comment) :
    exampleOutput block comments = comment.text.map markerResult := by
  simp only [exampleOutput, chosen, Option.bind_some, atIndex]
  cases comment.text <;> simp [Except.map, parseOutput_spec]

theorem exampleOutput_unselected (block : Option CommentSpan) (comments : List ExampleOutputComment)
    (miss : lastComment block (comments.map ExampleOutputComment.span) = none) :
    exampleOutput block comments = .ok ⟨[], false, false⟩ := by
  simp [exampleOutput, miss]

end GoLean.Go.Doc
