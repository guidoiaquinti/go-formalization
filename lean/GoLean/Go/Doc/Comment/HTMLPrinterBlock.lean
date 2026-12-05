import GoLean.Go.Doc.Comment.BlockHelpers
import GoLean.Go.Doc.Comment.Escape
import GoLean.Go.Doc.Comment.HeadingLevel

namespace GoLean.Go.Doc.Comment

private abbrev Bytes := List (BitVec 8)

private def htmlBytes (text : String) : Bytes :=
  text.toUTF8.data.toList.map (fun x => BitVec.ofNat 8 x.toNat)

private def escapeBlockBytes (bytes : Bytes) : Bytes :=
  ((htmlPrinterEscape true (some ⟨[], false⟩) bytes).map (·.bytes)).getD []

inductive HTMLBlockInline where
  | plain (body : Bytes)
  | italic (body : Bytes)

private def renderBlockInline : HTMLBlockInline → Bytes
  | .plain body => escapeBlockBytes body
  | .italic body => htmlBytes "<i>" ++ escapeBlockBytes body ++ htmlBytes "</i>"

abbrev HTMLBlockText := List HTMLBlockInline

structure HTMLBlockItem where
  number : List UInt8
  paragraphs : List HTMLBlockText

inductive HTMLBlock where
  | paragraph (body : HTMLBlockText)
  | heading (body : HTMLBlockText) (id : Bytes)
  | code (body : Bytes)
  | list (first : HTMLBlockItem) (rest : List HTMLBlockItem) (forceBetween : Bool)
  | fallback (typeName : Bytes)

private def htmlParagraphBytes (tight : Bool) (body : HTMLBlockText) : Bytes :=
  (if tight then [] else htmlBytes "<p>") ++ body.flatMap renderBlockInline ++ [10]

private def htmlListKind (first : HTMLBlockItem) : Bytes :=
  if first.number.isEmpty then htmlBytes "ul>\n" else htmlBytes "ol>\n"

private def htmlItems (tight : Bool) (next : List UInt8) : List HTMLBlockItem → Bytes
  | [] => []
  | item :: rest =>
    let number := item.number
    let writeValue := !number.isEmpty && number != next
    let next := if number.isEmpty then next else inc (if writeValue then number else next)
    let value := if writeValue then
      htmlBytes " value=\"" ++ number.map (fun n => BitVec.ofNat 8 n.toNat) ++ htmlBytes "\""
      else []
    htmlBytes "<li" ++ value ++ htmlBytes ">" ++
      item.paragraphs.flatMap (htmlParagraphBytes tight) ++ htmlItems tight next rest

/-- Go 1.27.0, src/go/doc/comment/html.go:31–92. Well-formed ordinary
blocks write into a live buffer. List items contain paragraphs, and heading
ID selection is projected to the string returned by its delegate. -/
def htmlPrinterBlock (prefixBytes : Bytes) (tight : Bool) (level : Int)
    (block : HTMLBlock) : Bytes × Bool :=
  match block with
  | .fallback typeName => (prefixBytes ++ (63 :: typeName), tight)
  | .paragraph body => (prefixBytes ++ htmlParagraphBytes tight body, tight)
  | .heading body id =>
    let level := htmlBytes (toString (headingLevel level))
    let idPart := if id.isEmpty then [] else htmlBytes " id=\"" ++ escapeBlockBytes id ++ [34]
    (prefixBytes ++ htmlBytes "<h" ++ level ++ idPart ++ [62] ++
      body.flatMap renderBlockInline ++ htmlBytes "</h" ++ level ++ htmlBytes ">\n", tight)
  | .code body =>
    (prefixBytes ++ htmlBytes "<pre>" ++ escapeBlockBytes body ++ htmlBytes "</pre>\n", tight)
  | .list first rest force =>
    let items := first :: rest
    let loose := (listBlankBetween force (some (items.map (fun item => some item.paragraphs.length)))).getD false
    let kind := htmlListKind first
    (prefixBytes ++ [60] ++ kind ++ htmlItems (!loose) [49] items ++ [60, 47] ++ kind, false)

theorem htmlPrinterBlock_paragraph (prefixBytes : Bytes) (tight : Bool)
    (level : Int) (body : HTMLBlockText) :
    htmlPrinterBlock prefixBytes tight level (.paragraph body) =
      (prefixBytes ++ (if tight then [] else [60, 112, 62]) ++ body.flatMap renderBlockInline ++ [10],
        tight) := by
  cases tight <;> simp [htmlPrinterBlock, htmlParagraphBytes, htmlBytes, List.append_assoc] <;> rfl

theorem htmlPrinterBlock_code (prefixBytes : Bytes) (tight : Bool) (level : Int) (body : Bytes) :
    htmlPrinterBlock prefixBytes tight level (.code body) =
      (prefixBytes ++ [60, 112, 114, 101, 62] ++ escapeBlockBytes body ++
        [60, 47, 112, 114, 101, 62, 10], tight) := rfl

theorem htmlPrinterBlock_heading (prefixBytes : Bytes) (tight : Bool) (level : Int) (body : HTMLBlockText)
    (id : Bytes) :
    htmlPrinterBlock prefixBytes tight level (.heading body id) =
      let tag := htmlBytes (toString (headingLevel level))
      (prefixBytes ++ [60, 104] ++ tag ++
        (if id.isEmpty then [] else [32, 105, 100, 61, 34] ++ escapeBlockBytes id ++ [34]) ++
        [62] ++ body.flatMap renderBlockInline ++ [60, 47, 104] ++ tag ++ [62, 10], tight) := rfl

theorem htmlPrinterBlock_list (prefixBytes : Bytes) (tight : Bool) (level : Int)
    (first : HTMLBlockItem) (rest : List HTMLBlockItem) (force : Bool) :
    let kind := if first.number.isEmpty then [117, 108, 62, 10] else [111, 108, 62, 10]
    let counts := (first :: rest).map (fun item => some item.paragraphs.length)
    let loose := (listBlankBetween force (some counts)).getD false
    htmlPrinterBlock prefixBytes tight level (.list first rest force) =
      (prefixBytes ++ [60] ++ kind ++ htmlItems (!loose) [49] (first :: rest) ++ [60, 47] ++ kind, false) := by
  cases h : first.number.isEmpty <;> simp [htmlPrinterBlock, htmlListKind, h] <;> rfl

private def lastNumber (prior : List HTMLBlockItem) : Option (List UInt8) :=
  (prior.reverse.find? (fun item => !item.number.isEmpty)).map HTMLBlockItem.number

private def expectedNumber (prior : List HTMLBlockItem) : List UInt8 :=
  ((lastNumber prior).map inc).getD [49]

private def numberedItemLayout (tight : Bool) (prior : List HTMLBlockItem) :
    List HTMLBlockItem → Bytes
  | [] => []
  | item :: rest =>
    let valuePart :=
      if item.number.isEmpty ∨ item.number = expectedNumber prior then []
      else htmlBytes " value=\"" ++ item.number.map UInt8.toBitVec ++ [34]
    htmlBytes "<li" ++ valuePart ++ [62] ++
      item.paragraphs.flatMap (htmlParagraphBytes tight) ++
      numberedItemLayout tight (prior ++ [item]) rest

private theorem expectedNumber_append (prior : List HTMLBlockItem) (item : HTMLBlockItem) :
    expectedNumber (prior ++ [item]) =
      if item.number.isEmpty then expectedNumber prior else inc item.number := by
  cases h : item.number.isEmpty <;>
    simp [expectedNumber, lastNumber, List.reverse_append, h]

private theorem htmlItems_numbering (tight : Bool) (prior items : List HTMLBlockItem) :
    htmlItems tight (expectedNumber prior) items = numberedItemLayout tight prior items := by
  induction items generalizing prior with
  | nil => rfl
  | cons item rest ih =>
    cases empty : item.number.isEmpty <;>
      by_cases equal : item.number = expectedNumber prior <;>
      simp [htmlItems, numberedItemLayout, empty, equal, expectedNumber_append, ← ih,
        htmlBytes] <;> rfl

/-- Numbering compares each nonempty item number to one plus the last
    nonempty number, or to 1 if none has appeared. An unnumbered item
    never emits a value attribute or changes that expected number. -/
theorem htmlPrinterBlock_listNumbering (prefixBytes : Bytes) (tight : Bool) (level : Int)
    (first : HTMLBlockItem) (rest : List HTMLBlockItem) (force : Bool) :
    let items := first :: rest
    let kind := if first.number.isEmpty then [117, 108, 62, 10] else [111, 108, 62, 10]
    let counts := items.map (fun item => some item.paragraphs.length)
    let loose := (listBlankBetween force (some counts)).getD false
    htmlPrinterBlock prefixBytes tight level (.list first rest force) =
      (prefixBytes ++ [60] ++ kind ++ numberedItemLayout (!loose) [] items ++ [60, 47] ++ kind,
        false) := by
  rw [htmlPrinterBlock_list]
  exact congrArg (fun body => (prefixBytes ++ [60] ++ _ ++ body ++ [60, 47] ++ _, false))
    (htmlItems_numbering _ [] (first :: rest))

theorem htmlPrinterBlock_fallback (prefixBytes : Bytes) (tight : Bool) (level : Int)
    (typeName : Bytes) :
    htmlPrinterBlock prefixBytes tight level (.fallback typeName) =
      (prefixBytes ++ [63] ++ typeName, tight) := by
  simp [htmlPrinterBlock, List.append_assoc]

end GoLean.Go.Doc.Comment
