import GoLean.Go.Doc.Comment.HTMLPrinterBlock
import GoLean.Go.Doc.Comment.Escape

namespace GoLean.Go.Doc.Comment

private abbrev Bytes := List (BitVec 8)

private def literal (text : String) : Bytes :=
  text.toUTF8.data.toList.map (BitVec.ofNat 8 ∘ UInt8.toNat)

private def escape (text : Bytes) : Bytes :=
  ((htmlPrinterEscape true (some ⟨[], false⟩) text).map (·.bytes)).getD []

inductive HTMLText where
  | empty
  | join (first rest : HTMLText)
  | plain (body : Bytes)
  | italic (body : Bytes)
  | link (url : Bytes) (body : HTMLText)
  | docLink (resolvedURL : Bytes) (body : HTMLText)

private def anchorStart (url : Bytes) : Bytes :=
  literal "<a href=\"" ++ escape url ++ literal "\">"

private def renderText : HTMLText → Bytes
  | .empty => []
  | .join first rest => renderText first ++ renderText rest
  | .plain body => escape body
  | .italic body => literal "<i>" ++ escape body ++ literal "</i>"
  | .link url body => anchorStart url ++ renderText body ++ literal "</a>"
  | .docLink url body =>
    if url.isEmpty then renderText body else anchorStart url ++ renderText body ++ literal "</a>"

/-- Go 1.27.0, src/go/doc/comment/html.go:109–136. The input projects nil
    interface entries to empty and doc link resolution to its returned bytes. -/
def htmlPrinterText (prefixBytes : Bytes) (text : HTMLText) : Bytes :=
  prefixBytes ++ renderText text

theorem htmlPrinterText_empty (prefixBytes : Bytes) :
    htmlPrinterText prefixBytes .empty = prefixBytes := by simp [htmlPrinterText, renderText]

theorem htmlPrinterText_join (prefixBytes : Bytes) (first rest : HTMLText) :
    htmlPrinterText prefixBytes (.join first rest) =
      htmlPrinterText (htmlPrinterText prefixBytes first) rest := by
  simp [htmlPrinterText, renderText, List.append_assoc]

theorem htmlPrinterText_plainItalic (prefixBytes body : Bytes) :
    htmlPrinterText prefixBytes (.plain body) = prefixBytes ++ escape body ∧
    htmlPrinterText prefixBytes (.italic body) =
      prefixBytes ++ literal "<i>" ++ escape body ++ literal "</i>" := by
  simp [htmlPrinterText, renderText, List.append_assoc]

theorem htmlPrinterText_links (prefixBytes url : Bytes) (body : HTMLText) :
    htmlPrinterText prefixBytes (.link url body) =
      htmlPrinterText (prefixBytes ++ anchorStart url) body ++ literal "</a>" ∧
    htmlPrinterText prefixBytes (.docLink url body) =
      if url = [] then htmlPrinterText prefixBytes body
      else htmlPrinterText (prefixBytes ++ anchorStart url) body ++ literal "</a>" := by
  cases url <;> simp [htmlPrinterText, renderText, List.append_assoc]

/-- Go 1.27.0, src/go/doc/comment/html.go:21–28. Start a fresh loose printer
    and empty buffer, thread state through each supported block and expose
    the resulting bytes. The empty document returns a nil byte slice. -/
def printerHTML (level : Int) (blocks : List HTMLBlock) : Option Bytes :=
  let bytes := (blocks.foldl (fun (state : Bytes × Bool) block =>
    htmlPrinterBlock state.1 state.2 level block) ([], false)).1
  if bytes.isEmpty then none else some bytes

private theorem htmlBlock_loose (prefixBytes : Bytes) (level : Int) (block : HTMLBlock) :
    htmlPrinterBlock prefixBytes false level block =
      (prefixBytes ++ (htmlPrinterBlock [] false level block).1, false) := by
  cases block <;> simp [htmlPrinterBlock, List.append_assoc]

private theorem foldHtmlBlocks (level : Int) (blocks : List HTMLBlock) (prefixBytes : Bytes) :
    blocks.foldl (fun (state : Bytes × Bool) block =>
      htmlPrinterBlock state.1 state.2 level block) (prefixBytes, false) =
      (prefixBytes ++ blocks.flatMap (fun block => (htmlPrinterBlock [] false level block).1), false) := by
  induction blocks generalizing prefixBytes with
  | nil => simp
  | cons block rest ih =>
    rw [List.foldl_cons, htmlBlock_loose, ih]
    simp [List.append_assoc]

theorem printerHTML_spec (level : Int) (blocks : List HTMLBlock) :
    printerHTML level blocks =
      let bytes := blocks.flatMap (fun block => (htmlPrinterBlock [] false level block).1)
      if bytes = [] then none else some bytes := by
  simp [printerHTML, foldHtmlBlocks]

theorem printerHTML_empty (level : Int) : printerHTML level [] = none := rfl

end GoLean.Go.Doc.Comment
