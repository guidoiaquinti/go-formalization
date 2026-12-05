import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.PackageRender

open GoLean.Go.Doc

private def field (row : List Int) : IO (List UInt8 × List Int) := do
  let len :: tail := row | throw (IO.userError "missing field length")
  if len < 0 || tail.length < len.toNat then throw (IO.userError "invalid field length")
  let bytes ← (tail.take len.toNat).mapM fun byte => return (← wordInput 8 byte).toNat.toUInt8
  return (bytes, tail.drop len.toNat)

private def wire (result : Option (List UInt8)) : String :=
  result.elim "panic" fun bytes =>
    "bytes:" ++ String.intercalate "," (bytes.map fun b => toString b.toNat)

def main : IO Unit := runTuple fun row => do
  let category :: parses :: h :: m :: t :: row := row |
    throw (IO.userError "expected receiver and delegate result flags")
  let (text, row) ← field row
  let (html, row) ← field row
  let (markdown, row) ← field row
  let (plain, row) ← field row
  if !row.isEmpty then throw (IO.userError "unexpected extra field")
  let receiver := if category == 0 then none else some category.toNat
  let parse (p : ParserAllocation) (raw : List UInt8) : Option Unit :=
    if parses != 0 && p.identity == 1 && p.words.isNone &&
        p.lookupPackage.receiver == receiver && p.lookupSym.receiver == receiver &&
        p.lookupPackage.method == .lookupPackage && p.lookupSym.method == .lookupSym && raw == text
    then some () else none
  let render (mode : RenderMode) (p : PrinterAllocation) (_ : Unit) : Option (List UInt8) :=
    let config := p.config
    if p.identity != 0 || config.headingLevel != 0 || config.textWidth != 0 ||
        config.hasHeadingID || config.hasDocLinkURL || !config.docLinkBaseURL.isEmpty ||
        !config.textPrefix.isEmpty || !config.textCodePrefix.isEmpty then none else
    match mode with
    | .html => if h == 0 then none else some html
    | .markdown => if m == 0 then none else some markdown
    | .text => if t == 0 then none else some plain
  return String.intercalate " | " [
    wire (packageHTML receiver 0 text parse render),
    wire (packageMarkdown receiver 0 text parse render),
    wire (packageText receiver 0 text parse render)]
