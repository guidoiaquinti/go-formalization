import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.Comment.TextPrinterBlock

open GoLean.Go.Doc.Comment

private def field (row : List Int) : IO (List (BitVec 8) × List Int) := do
  let size :: rest := row | throw (IO.userError "missing field size")
  if size < 0 || rest.length < size.toNat then throw (IO.userError "invalid field size")
  return (← (rest.take size.toNat).mapM (wordInput 8), rest.drop size.toNat)

private def readInline (row : List Int) : IO (HeadingText × List Int) := do
  let (plain, row) ← field row
  let (italic, row) ← field row
  let (target, row) ← field row
  return (.plain plain (.italic italic (.link (.docLink (.plain target .empty) .empty) .empty)), row)

private def paragraphs : Nat → List Int → IO (List (Option HeadingText) × List Int)
  | 0, row => pure ([], row)
  | count + 1, tag :: row => do
    let (body, row) ← if tag == 1 then do
      let (body, next) ← readInline row
      pure (some body, next)
      else pure (none, row)
    let (rest, row) ← paragraphs count row
    return (body :: rest, row)
  | _, _ => throw (IO.userError "incomplete paragraph")

private def items : Nat → List Int → IO (List (Option PlainListItem) × List Int)
  | 0, row => pure ([], row)
  | count + 1, present :: row => do
    let (item, row) ← if present == 0 then pure (none, row) else do
      let (number, row) ← field row
      let length :: row := row | throw (IO.userError "missing paragraph count")
      let (paragraphs, row) ← paragraphs length.toNat row
      pure (some ⟨number.map UInt8.ofBitVec, paragraphs⟩, row)
    let (tail, row) ← items count row
    return (item :: tail, row)
  | _, _ => throw (IO.userError "incomplete list item")

private def readBlock (row : List Int) : IO (PlainPrinterBlock × List Int) := do
  let kind :: data := row | throw (IO.userError "missing block kind")
  match kind with
  | -1 => return (.paragraph none, data)
  | -2 => return (.heading none, data)
  | -3 => return (.code none, data)
  | -4 => return (.list none false, data)
  | 1 | 2 =>
    let (body, row) ← readInline data
    return (if kind == 1 then .paragraph (some body) else .heading (some body), row)
  | 3 =>
    let (body, row) ← field data
    return (.code (some (body.map UInt8.ofBitVec)), row)
  | 4 =>
    let force :: count :: row := data | throw (IO.userError "missing list fields")
    let (items, row) ← items count.toNat row
    return (.list (some items) (force == 1), row)
  | _ => return (.ignored, data)

private def wire (bytes : List UInt8) : String :=
  String.intercalate "," (bytes.map (toString ∘ UInt8.toNat))

def main : IO Unit := runTuple fun row => do
  let present :: buffer :: width :: row := row | throw (IO.userError "missing printer mode")
  let (lead, row) ← field row
  let (code, row) ← field row
  let (scratch, row) ← field row
  let (output, row) ← field row
  let (block, rest) ← readBlock row
  if !rest.isEmpty then throw (IO.userError "extra block data")
  let printer := if present == 0 then none else
    some ⟨⟨lead.map UInt8.ofBitVec, width, scratch.map UInt8.ofBitVec⟩, code.map UInt8.ofBitVec⟩
  let output := if buffer == 0 then none else some (output.map UInt8.ofBitVec)
  let result := textPrinterBlock printer output block
  return (if result.panicked then "panic" else "ok") ++ ":" ++
    (result.printer.map (fun p => wire p.base.long)).getD "nil" ++ ":" ++
    (result.output.map wire).getD "nil"
