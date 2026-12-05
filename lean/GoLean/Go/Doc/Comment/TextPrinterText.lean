import GoLean.Go.Doc.Comment.InlineRender
import GoLean.Go.Doc.Comment.Wrap
import GoLean.Strings.Fields

namespace GoLean.Go.Doc.Comment

private abbrev Bytes := List UInt8

structure PlainTextPrinter where
  linePrefix : Bytes
  width : Int
  long : Bytes

structure TextPrinterTextResult where
  panicked : Bool
  printer : Option PlainTextPrinter
  output : Option Bytes

private def wordFields (bytes : List (BitVec 8)) : List Bytes :=
  (GoLean.Strings.fields bytes).map (List.map UInt8.ofNat)

private def joinWords (words : List Bytes) : Bytes := List.intercalate [32] words

private def wordLines (words : List Bytes) : List Nat → List Bytes
  | start :: stop :: rest =>
    joinWords ((words.drop start).take (stop - start)) :: wordLines words (stop :: rest)
  | _ => []

private def writeTextLines (linePrefix indent : Bytes) :
    Option Bytes → Bool → List Bytes → Option Bytes
  | output, _, [] => output
  | output, first, line :: rest =>
    let output := output.map (fun bytes => bytes ++ (if first then [] else linePrefix ++ indent) ++ line)
    writeTextLines linePrefix indent (writeNL output) false rest

/-- Go 1.27.0, src/go/doc/comment/text.go:137–161. Append inline text to the
    scratch builder, split it into fields, and reset the scratch before
    writing lines. The output projection is the buffer's unread bytes. -/
def textPrinterText (printer : Option PlainTextPrinter) (output : Option Bytes)
    (indent : Bytes) (text : HeadingText) : TextPrinterTextResult :=
  match printer with
  | none => ⟨true, none, output⟩
  | some p =>
    let grown := oneLongLine true (some (p.long.map UInt8.toBitVec)) text
    let words := wordFields ((grown.bind id).getD [])
    let cleared := some {p with long := []}
    let breaks := if p.width < 0 || words.isEmpty then some [0, words.length]
      else wrap words (p.width - (GoLean.Unicode.Utf8.runeCountInString (indent.map UInt8.toNat) : Int))
    match breaks with
    | none => ⟨true, cleared, output⟩
    | some breaks =>
      let written := writeTextLines p.linePrefix indent output true (wordLines words breaks)
      ⟨written.isNone, cleared, written⟩

private def appendLine (output : Option Bytes) (line : Bytes) : Option Bytes :=
  writeNL (output.map (· ++ line))

private theorem renderFollowing (linePrefix indent : Bytes) (output : Option Bytes) (rest : List Bytes) :
    writeTextLines linePrefix indent output false rest =
      rest.foldl (fun running line => appendLine running (linePrefix ++ indent ++ line)) output := by
  induction rest generalizing output with
  | nil => rfl
  | cons line rest ih =>
    simp [writeTextLines, appendLine, ih, List.append_assoc]

/-- Every rendered continuation line receives both linePrefix and indent.
    The first line uses the buffer as supplied by the caller. -/
theorem textPrinterText_spec (p : PlainTextPrinter) (output : Option Bytes)
    (indent : Bytes) (text : HeadingText) :
    let words := wordFields (p.long.map UInt8.toBitVec ++ headingTextBytes text)
    let breaks := if p.width < 0 || words.isEmpty then some [0, words.length]
      else wrap words (p.width - (GoLean.Unicode.Utf8.runeCountInString (indent.map UInt8.toNat) : Int))
    let state := some {p with long := []}
    textPrinterText (some p) output indent text =
      match breaks with
      | none => ⟨true, state, output⟩
      | some cuts =>
        let content := match wordLines words cuts with
          | [] => output
          | first :: rest =>
            rest.foldl (fun running line => appendLine running (p.linePrefix ++ indent ++ line))
              (appendLine output first)
        ⟨content.isNone, state, content⟩ := by
  simp only [textPrinterText, oneLongLine_spec, Option.bind_some, id_eq, Option.getD_some]
  generalize h : (if p.width < 0 || List.isEmpty (wordFields
    (p.long.map UInt8.toBitVec ++ headingTextBytes text)) then _ else _) = cuts
  cases cuts with
  | none => rfl
  | some cuts =>
    cases lines : wordLines (wordFields (p.long.map UInt8.toBitVec ++ headingTextBytes text)) cuts with
    | nil => simp [lines, writeTextLines]
    | cons word rest =>
      simp [lines, writeTextLines, renderFollowing, appendLine]

/-- With wrapping disabled, the normalized fields form exactly one line. -/
theorem textPrinterText_unwrapped (p : PlainTextPrinter) (output : Option Bytes)
    (indent : Bytes) (text : HeadingText) (disabled : p.width < 0) :
    let words := wordFields (p.long.map UInt8.toBitVec ++ headingTextBytes text)
    let written := appendLine output (joinWords words)
    textPrinterText (some p) output indent text =
      ⟨written.isNone, some {p with long := []}, written⟩ := by
  simp [textPrinterText_spec, disabled, wordLines, joinWords]

theorem textPrinterText_nil (output : Option Bytes) (indent : Bytes) (text : HeadingText) :
    textPrinterText none output indent text = ⟨true, none, output⟩ := rfl

end GoLean.Go.Doc.Comment
