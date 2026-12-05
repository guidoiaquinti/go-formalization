import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.Synopsis

open GoLean.Go.Doc

private def field (row : List Int) : IO (SynopsisBytes × List Int) := do
  let len :: tail := row | throw (IO.userError "missing field length")
  if len < 0 || tail.length < len.toNat then throw (IO.userError "invalid field length")
  let bytes ← (tail.take len.toNat).mapM (wordInput 8)
  return (bytes, tail.drop len.toNat)

private def fields : Nat → List Int → IO (List SynopsisBytes × List Int)
  | 0, row => pure ([], row)
  | n + 1, row => do
    let (one, row) ← field row
    let (rest, row) ← fields n row
    return (one :: rest, row)

private def parseProbe (expectedReceiver : Option Nat) (sentence : SynopsisBytes)
    (kind : Int) : SynopsisParse Nat := fun parser raw =>
  if parser.identity != 1 || parser.lookupPackage.receiver != expectedReceiver ||
      parser.lookupSym.receiver != expectedReceiver || parser.lookupPackage.method != .lookupPackage ||
      parser.lookupSym.method != .lookupSym || !parser.words.isNone || raw != sentence then none
  else
    match kind with
    | 2 => some []
    | 3 => some [.other, .paragraph 2]
    | 4 => some [.paragraph 1, .paragraph 2]
    | _ => none

private def renderProbe (bytes : SynopsisBytes) : SynopsisRender Nat := fun printer paragraph =>
  let config := printer.config
  if printer.identity == 0 && config.textWidth == -1 && config.headingLevel == 0 &&
      !config.hasHeadingID && !config.hasDocLinkURL && config.docLinkBaseURL.isEmpty &&
      config.textPrefix.isEmpty && config.textCodePrefix.isEmpty && paragraph == 1
  then some bytes else none

private def wire (result : Option SynopsisBytes) : String :=
  result.elim "panic" fun bytes =>
    "bytes:" ++ String.intercalate "," (bytes.map fun b => toString b.toNat)

def main : IO Unit := runTuple fun row => do
  let category :: count :: receiverKind :: zeroKind :: row := row |
    throw (IO.userError "expected receiver category, prefix count, and parse branches")
  let (prefixes, row) ← fields count.toNat row
  let (text, row) ← field row
  let (sentence, row) ← field row
  let (receiverBytes, row) ← field row
  let (zeroBytes, row) ← field row
  if !row.isEmpty then throw (IO.userError "unexpected extra field")
  let receiver := if category == 0 then none else some category.toNat
  let method := packageSynopsis receiver prefixes text
    (parseProbe receiver sentence receiverKind) (renderProbe receiverBytes)
  let plain := synopsis prefixes text (parseProbe (some 1) sentence zeroKind) (renderProbe zeroBytes)
  return wire method ++ " | " ++ wire plain
