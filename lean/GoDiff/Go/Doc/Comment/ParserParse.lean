import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.Comment.ParserParse

open GoLean.Go.Doc.Comment

private def bytes (s : String) : DocNameBytes :=
  s.toUTF8.data.toList.map UInt8.toBitVec

private def wire (data : DocNameBytes) : String :=
  String.intercalate "," (data.map (toString ∘ BitVec.toNat))

private def showText : ParsedText → String
  | .plain body => "p:" ++ wire body
  | .italic body => "i:" ++ wire body
  | .link body url italics => (if italics then "li:" else "lp:") ++ wire body ++ ":" ++ wire url

private def showLabel (label : Option (List ParsedText)) : String :=
  label.map (fun nodes => String.intercalate "|" (nodes.map showText)) |>.getD "nil"

private def showNode : LinkedTextNode → String
  | .text t => showText t
  | .explicitLink url label => "el:" ++ wire url ++ ":" ++ showLabel label
  | .documentationLink target label =>
    "dl:" ++ wire target.importPath ++ ":" ++ wire target.receiver ++ ":" ++
      wire target.name ++ ":" ++ showLabel label

private def showParagraph (body : RenderedParagraph) : String :=
  body.map (fun nodes => String.intercalate ";" (nodes.map showNode)) |>.getD "nil"

private def showBlock : ParserBlock → String
  | .paragraph body => "P" ++ showParagraph body
  | .heading body => "H" ++ wire body
  | .code body => "C" ++ wire body
  | .list items before between =>
    s!"L{before}:{between}:" ++ String.intercalate "/" (items.map fun item =>
      wire item.number ++ ":" ++ String.intercalate "~" (item.paragraphs.map showParagraph))

def main : IO Unit := runTuple fun row => do
  let width :: mode :: input := row | throw (IO.userError "missing parser configuration")
  let input ← input.mapM (wordInput 8)
  let settings : Option ParserSettings := match mode with
    | 0 => none
    | 1 => some ⟨none, none, none⟩
    | _ => some ⟨some [(bytes "Go", []), (bytes "Ref", bytes "https://example.org/ref")],
        some fun name => .ok (if name == bytes "guide" then some (bytes "example.org/doc") else none),
        some fun recv name => .ok (recv == [] && name == bytes "Go" ||
          recv == bytes "Type" && name == bytes "Method")⟩
  match parserParse width.toNat settings input with
  | .error () => return "panic"
  | .ok doc =>
    let blocks := String.intercalate "#" (doc.blocks.map showBlock)
    let defs := String.intercalate ";" (doc.definitions.map (fun defn =>
      s!"{wire defn.value.text}:{wire defn.value.url}:{defn.used}"))
    return blocks ++ "@" ++ defs
