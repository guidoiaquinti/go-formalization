import GoLean.Go.Doc.Comment.HeadingDefaultID
import GoLean.Go.Doc.Comment.LineLayout
import GoLean.Strings.ContainsAny
import GoLean.Unicode.Classification
import GoLean.Unicode.Utf8.DecodeLastRuneInString

namespace GoLean.Go.Doc.Comment

private abbrev Bytes := List (BitVec 8)

private def atSigned (all : List Bytes) (off : BitVec w) : Option Bytes :=
  if off.toInt < 0 then none else all[off.toNat]?

private def headingContext (all : List Bytes) (off : BitVec w) : Option Bool := do
  if off.toInt ≤ 0 then return false
  let previous ← atSigned all (off - 1)
  if !previous.isEmpty || (off + 2).toInt ≥ (all.length : Int) then return false
  let following ← atSigned all (off + 1)
  if !following.isEmpty then return false
  let body ← atSigned all (off + 2)
  return (leadingSpace (body.map (fun b => UInt8.ofNat b.toNat))).isEmpty

/-- Each Cut loop skips bytes up to the delimiter and checks the remaining
    suffix. Test at precisely those byte positions in one structural scan. -/
private def checkOccurrences (delimiter : BitVec 8) (valid : Bytes → Bool) : Bytes → Bool
  | [] => true
  | first :: rest =>
    if first == delimiter then valid rest && checkOccurrences delimiter valid rest
    else checkOccurrences delimiter valid rest

private theorem checkOccurrences_spec (delimiter : BitVec 8) (valid : Bytes → Bool)
    (bytes : Bytes) :
    checkOccurrences delimiter valid bytes = true ↔
      ∀ left right, bytes = left ++ delimiter :: right → valid right = true := by
  induction bytes with
  | nil => simp [checkOccurrences]
  | cons first rest ih =>
    constructor
    · intro accepted left right split
      have tail : checkOccurrences delimiter valid rest = true := by
        by_cases equal : first = delimiter <;> simp_all [checkOccurrences]
      cases left with
      | nil =>
        simp only [List.nil_append, List.cons.injEq] at split
        obtain ⟨rfl, rfl⟩ := split
        simpa [checkOccurrences, tail] using accepted
      | cons head pre =>
        simp only [List.cons_append, List.cons.injEq] at split
        exact ih.mp tail pre right split.2
    · intro all
      have tail : checkOccurrences delimiter valid rest = true :=
        ih.mpr (fun left right split => all (first :: left) right (congrArg (first :: ·) split))
      by_cases equal : first = delimiter
      · subst first
        simp [checkOccurrences, tail, all [] rest rfl]
      · simp [checkOccurrences, equal, tail]

private def possessive (suffix : Bytes) : Bool :=
  match suffix with
  | [115] | 115 :: 32 :: _ => true
  | _ => false

private def periodSuffix (suffix : Bytes) : Bool :=
  match suffix with
  | [] => false
  | first :: _ => first != 32

private def forbidden : List Nat :=
  ";:!?+*/=[]{}_^°&§~%#@<\">\\".toUTF8.data.toList.map UInt8.toNat

private def headingEndpoints (bytes : Bytes) : Bool :=
  let raw := bytes.map BitVec.toNat
  let first := Int.ofNat (Unicode.Utf8.decodeRuneInString raw).1
  let last := Int.ofNat (Unicode.Utf8.decodeLastRuneInString raw).1
  (Unicode.Classification.isLetter first && Unicode.Classification.isUpper first) &&
    (Unicode.Classification.isLetter last || Unicode.Classification.isDigit last)

/-- Go 1.27.0, src/go/doc/comment/parse.go:568–615. None encodes an
    index panic. The context checks occur before inspecting heading text. -/
def isOldHeading (line : Bytes) (all : List Bytes) (off : BitVec w) : Option Bool := do
  let context ← headingContext all off
  if !context then return false
  let text := Strings.trimSpace line
  return headingEndpoints text &&
    !Strings.containsAny (text.map BitVec.toNat) forbidden &&
    checkOccurrences 39 possessive text &&
    checkOccurrences 46 periodSuffix text

theorem isOldHeading_spec (line : Bytes) (all : List Bytes) (off : BitVec w) :
    isOldHeading line all off = some true ↔
      let text := Strings.trimSpace line
      headingContext all off = some true ∧
      headingEndpoints text = true ∧
      Strings.containsAny (text.map BitVec.toNat) forbidden = false ∧
      (∀ before after, text = before ++ 39 :: after → possessive after = true) ∧
      (∀ before after, text = before ++ 46 :: after → periodSuffix after = true) := by
  cases checked : headingContext all off with
  | none => simp [isOldHeading, checked]
  | some valid =>
    cases valid <;> simp [isOldHeading, checked, checkOccurrences_spec, and_assoc]

theorem isOldHeading_context (line : Bytes) (all : List Bytes) (off : BitVec w)
    (positive : 0 < off.toInt) (invalid : atSigned all (off - 1) = none) :
    isOldHeading line all off = none := by
  simp only [isOldHeading, headingContext, ite_eq_right (show ¬ off.toInt ≤ 0 by omega), invalid]
  rfl

structure OldHeadingBlock where
  text : HeadingText

/-- Go 1.27.0, src/go/doc/comment/parse.go:618–620. Construct a Heading
    containing one Plain with the trimmed bytes. The receiver is unread. -/
def oldHeading (receiver : Option α) (line : Bytes) : OldHeadingBlock :=
  let _ := receiver
  ⟨.plain (Strings.trimSpace line) .empty⟩

theorem oldHeading_spec (receiver : Option α) (line : Bytes) :
    (oldHeading receiver line).text = .plain (Strings.trimSpace line) .empty ∧
    (oldHeading (none : Option α) line).text = (oldHeading receiver line).text := ⟨rfl, rfl⟩

end GoLean.Go.Doc.Comment
