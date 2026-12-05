import GoLean.Go.Doc.Comment.LexicalBytes
import GoLean.Strings.TrimSpace
import GoLean.Unicode.Utf8.DecodeRuneInString

namespace GoLean.Go.Doc.Comment

/-- Finite heading text, representing a nil interface as an ignored node.
Explicit link targets do not enter the text rendering. -/
inductive HeadingText where
  | empty
  | plain (bytes : List (BitVec 8)) (rest : HeadingText)
  | italic (bytes : List (BitVec 8)) (rest : HeadingText)
  | link (body rest : HeadingText)
  | docLink (body rest : HeadingText)
  | ignored (rest : HeadingText)

/-- Go 1.27.0 src/go/doc/comment/text.go:166–179. Concatenate before
decoding so UTF-8 bytes split across adjacent text nodes can combine. -/
def headingTextBytes : HeadingText → List (BitVec 8)
  | .empty => []
  | .plain bytes rest | .italic bytes rest => bytes ++ headingTextBytes rest
  | .link body rest | .docLink body rest => headingTextBytes body ++ headingTextBytes rest
  | .ignored rest => headingTextBytes rest

private def headingRunes : Nat → List Nat → List Nat
  | 0, _ | _, [] => []
  | fuel + 1, bytes =>
    let (rune, width) := GoLean.Unicode.Utf8.decodeRuneInString bytes
    rune :: headingRunes fuel (bytes.drop width)

private def anchorRune (rune : Nat) : Nat :=
  if rune < 128 && isIdentASCII (BitVec.ofNat 8 rune) then rune else 95

/-- Go 1.27.0 src/go/doc/comment/print.go:127–147. -/
def headingDefaultID (text : HeadingText) : List Nat :=
  let bytes := GoLean.Strings.trimSpace (headingTextBytes text)
  if bytes.isEmpty then []
  else [104, 100, 114, 45] ++ (headingRunes bytes.length (bytes.map BitVec.toNat)).map anchorRune

private theorem rune_ascii (rune : Nat) :
    anchorRune rune =
      if (48 ≤ rune ∧ rune ≤ 57) ∨ (65 ≤ rune ∧ rune ≤ 90) ∨
          rune = 95 ∨ (97 ≤ rune ∧ rune ≤ 122) then rune else 95 := by
  by_cases ascii : rune < 128
  · have bitvecValue : (BitVec.ofNat 8 rune).toNat = rune :=
      Nat.mod_eq_of_lt (by omega)
    simp only [anchorRune, ascii, decide_true, Bool.true_and, isIdentASCII_spec,
      BitVec.le_def, bitvecValue, ← BitVec.toNat_inj]
    rfl
  · have noIdent : ¬ ((48 ≤ rune ∧ rune ≤ 57) ∨ (65 ≤ rune ∧ rune ≤ 90) ∨
          rune = 95 ∨ (97 ≤ rune ∧ rune ≤ 122)) := by omega
    simp [anchorRune, ascii, noIdent]

/-- Every rune retained after trimming produces exactly one output byte.
The arithmetic ranges describe the identifier independently of the bitmap. -/
theorem headingDefaultID_spec (text : HeadingText) :
    headingDefaultID text =
      match GoLean.Strings.trimSpace (headingTextBytes text) with
      | [] => []
      | head :: tail =>
        [104, 100, 114, 45] ++
          (headingRunes (tail.length + 1) ((head :: tail).map BitVec.toNat)).map (fun rune =>
            if (48 ≤ rune ∧ rune ≤ 57) ∨ (65 ≤ rune ∧ rune ≤ 90) ∨
                rune = 95 ∨ (97 ≤ rune ∧ rune ≤ 122) then rune else 95) := by
  unfold headingDefaultID
  cases GoLean.Strings.trimSpace (headingTextBytes text)
  · rfl
  · simp only [List.isEmpty_cons, Bool.false_eq_true, ite_false, List.length_cons]
    rw [funext rune_ascii]

end GoLean.Go.Doc.Comment
