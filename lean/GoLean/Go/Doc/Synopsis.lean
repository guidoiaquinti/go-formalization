import GoLean.Go.Doc.PackageParser
import GoLean.Go.Doc.PackagePrinter
import GoLean.Strings.CutPrefix
import GoLean.Strings.ToLower
import GoLean.Strings.TrimSpace
import GoLean.Unicode.Classification
import GoLean.Unicode.Utf8.DecodeRuneInString

namespace GoLean.Go.Doc

abbrev SynopsisBytes := List (BitVec 8)

private def normalizeSentenceRune (rune : Nat) : Nat :=
  if rune == 10 || rune == 13 || rune == 9 then 32 else rune

private def sentenceEnd (before2 before1 previous current : Nat) : Bool :=
  if current == 32 && previous == 46 then
    !Unicode.Classification.isUpper before1 || Unicode.Classification.isUpper before2
  else previous == 0x3002 || previous == 0xff0e

private def scanSentence : Nat → Nat → Nat → Nat → Nat → List Nat → Nat
  | 0, offset, _, _, _, _ => offset
  | _, offset, _, _, _, [] => offset
  | fuel + 1, offset, before2, before1, previous, bytes =>
    let (rune, width) := Unicode.Utf8.decodeRuneInString bytes
    let current := normalizeSentenceRune rune
    if sentenceEnd before2 before1 previous current then offset
    else scanSentence fuel (offset + width) before1 previous current (bytes.drop width)

/-- Go 1.27.0, src/go/doc/synopsis.go:16–31. Preserve the bytes before
the first eligible rune boundary. -/
def firstSentence (text : SynopsisBytes) : SynopsisBytes :=
  text.take (scanSentence text.length 0 0 0 0 (text.map BitVec.toNat))

/-- The matching offsets, in scan order, followed by the terminal offset. -/
private def sentenceCuts : Nat → Nat → Nat → Nat → Nat → List Nat → List Nat
  | 0, offset, _, _, _, _ => [offset]
  | _, offset, _, _, _, [] => [offset]
  | fuel + 1, offset, before2, before1, previous, bytes =>
    let (rune, width) := Unicode.Utf8.decodeRuneInString bytes
    let current := normalizeSentenceRune rune
    let later := sentenceCuts fuel (offset + width) before1 previous current (bytes.drop width)
    if sentenceEnd before2 before1 previous current then offset :: later else later

private theorem scanSentence_firstCut (fuel offset before2 before1 previous : Nat)
    (bytes : List Nat) (fallback : Nat) :
    scanSentence fuel offset before2 before1 previous bytes =
      (sentenceCuts fuel offset before2 before1 previous bytes).headD fallback := by
  induction fuel generalizing offset before2 before1 previous bytes with
  | zero => rfl
  | succ fuel ih =>
    cases bytes with
    | nil => rfl
    | cons lead tail =>
      simp only [scanSentence, sentenceCuts]
      split
      · rfl
      · exact ih _ _ _ _ _

theorem firstSentence_exactCut (text : SynopsisBytes) :
    firstSentence text =
      text.take ((sentenceCuts text.length 0 0 0 0 (text.map BitVec.toNat)).headD 0) := by
  simp only [firstSentence, scanSentence_firstCut _ _ _ _ _ _ 0]

theorem firstSentence_prefix (text : SynopsisBytes) :
    ∃ rest, firstSentence text ++ rest = text := by
  exact ⟨text.drop _, List.take_append_drop _ _⟩

private def hasIllegalPrefix (illegal : List SynopsisBytes) (text : SynopsisBytes) : Bool :=
  let lower := (Strings.toLower text).map (BitVec.ofNat 8)
  illegal.any fun candidate => Strings.hasPrefix lower candidate

inductive SynopsisContent (α : Type) where
  | paragraph (content : α)
  | other

abbrev SynopsisParse (α : Type) :=
  ParserAllocation → SynopsisBytes → Option (List (SynopsisContent α))
abbrev SynopsisRender (α : Type) :=
  PrinterAllocation → α → Option SynopsisBytes

private def unwrappedPrinter (receiver : Option Nat) : PrinterAllocation :=
  let printer := (packagePrinter receiver 0).1
  { printer with config := { printer.config with textWidth := -1 } }

/-- Go 1.27.0, src/go/doc/synopsis.go:59–78. Only the leading paragraph is
sent to the text printer. The parser and paragraph renderer are delegated. -/
def packageSynopsis (receiver : Option Nat) (illegal : List SynopsisBytes)
    (text : SynopsisBytes) (parse : SynopsisParse α) (render : SynopsisRender α) :
    Option SynopsisBytes := do
  let sentence := firstSentence text
  if hasIllegalPrefix illegal sentence then return []
  let printer := unwrappedPrinter receiver
  let content ← parse (packageParser receiver 1).1 sentence
  match content with
  | .paragraph first :: _ => (render printer first).map Strings.trimSpace
  | _ => some []

/-- Go 1.27.0, src/go/doc/synopsis.go:37–40. The plain form constructs a
zero-valued package and delegates to its method. -/
def synopsis (illegal : List SynopsisBytes) (text : SynopsisBytes)
    (parse : SynopsisParse α) (render : SynopsisRender α) : Option SynopsisBytes :=
  packageSynopsis (some 1) illegal text parse render

theorem packageSynopsis_illegal (receiver : Option Nat) (illegal : List SynopsisBytes)
    (text : SynopsisBytes) (parse : SynopsisParse α) (render : SynopsisRender α)
    (blocked : hasIllegalPrefix illegal (firstSentence text) = true) :
    packageSynopsis receiver illegal text parse render = some [] := by
  simp [packageSynopsis, blocked]

theorem packageSynopsis_paragraph (receiver : Option Nat) (illegal : List SynopsisBytes)
    (text : SynopsisBytes) (parse : SynopsisParse α) (render : SynopsisRender α)
    (first : α) (rest : List (SynopsisContent α))
    (allowed : hasIllegalPrefix illegal (firstSentence text) = false)
    (parsed : parse (packageParser receiver 1).1 (firstSentence text) = some (.paragraph first :: rest)) :
    packageSynopsis receiver illegal text parse render =
      (render (unwrappedPrinter receiver) first).map Strings.trimSpace := by
  simp [packageSynopsis, allowed, parsed]

theorem packageSynopsis_emptyOrOther (receiver : Option Nat) (illegal : List SynopsisBytes)
    (text : SynopsisBytes) (parse : SynopsisParse α) (render : SynopsisRender α)
    (parsed : parse (packageParser receiver 1).1 (firstSentence text) = some [] ∨
      ∃ rest, parse (packageParser receiver 1).1 (firstSentence text) = some (.other :: rest)) :
    packageSynopsis receiver illegal text parse render = some [] := by
  rcases parsed with empty | ⟨rest, other⟩
  · simp [packageSynopsis, empty]
  · simp [packageSynopsis, other]

theorem packageSynopsis_parserPanic (receiver : Option Nat) (illegal : List SynopsisBytes)
    (text : SynopsisBytes) (parse : SynopsisParse α) (render : SynopsisRender α)
    (allowed : hasIllegalPrefix illegal (firstSentence text) = false)
    (failed : parse (packageParser receiver 1).1 (firstSentence text) = none) :
    packageSynopsis receiver illegal text parse render = none := by
  simp [packageSynopsis, allowed, failed]

theorem synopsis_zeroPackage (illegal : List SynopsisBytes) (text : SynopsisBytes)
    (parse : SynopsisParse α) (render : SynopsisRender α) :
    synopsis illegal text parse render = packageSynopsis (some 1) illegal text parse render := rfl

end GoLean.Go.Doc
