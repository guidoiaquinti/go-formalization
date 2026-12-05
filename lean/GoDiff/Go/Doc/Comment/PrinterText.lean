import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.Comment.PrinterText

open GoLean.Go.Doc.Comment

private def field (row : List Int) : IO (List (BitVec 8) × List Int) := do
  let size :: rest := row | throw (IO.userError "missing field size")
  if size < 0 || rest.length < size.toNat then throw (IO.userError "invalid field size")
  return (← (rest.take size.toNat).mapM (wordInput 8), rest.drop size.toNat)

private def paragraphs : Nat → List Int → IO (List (Option HeadingText) × List Int)
  | 0, row => pure ([], row)
  | count + 1, row => do
    let (body, row) ← field row
    let (tail, row) ← paragraphs count row
    return (some (.plain body .empty) :: tail, row)

private def items : Nat → List Int → IO (List (Option PlainListItem) × List Int)
  | 0, row => pure ([], row)
  | count + 1, tag :: row => do
    let (item, row) ← if tag == 0 then pure (none, row) else do
      let (number, row) ← field row
      let size :: row := row | throw (IO.userError "missing paragraph count")
      let (paragraphs, row) ← paragraphs size.toNat row
      pure (some ⟨number.map UInt8.ofBitVec, paragraphs⟩, row)
    let (tail, row) ← items count row
    return (item :: tail, row)
  | _, _ => throw (IO.userError "incomplete item")

private def block (row : List Int) : IO TextPrintBlock := do
  let kind :: data := row | throw (IO.userError "missing block kind")
  match kind with
  | -1 => return ⟨.paragraph none, false⟩
  | -2 => return ⟨.heading none, false⟩
  | -3 => return ⟨.code none, false⟩
  | -4 => return ⟨.list none false, false⟩
  | 1 | 2 | 3 =>
    let (body, _) ← field data
    let bodyBlock := if kind == 1 then PlainPrinterBlock.paragraph (some (.plain body .empty))
      else if kind == 2 then .heading (some (.plain body .empty))
      else .code (some (body.map UInt8.ofBitVec))
    return ⟨bodyBlock, false⟩
  | 4 =>
    let before :: between :: count :: row := data | throw (IO.userError "missing list fields")
    let (items, _) ← items count.toNat row
    return ⟨.list (some items) (between == 1), before == 1⟩
  | _ => return ⟨.ignored, false⟩

private def link (row : List Int) : IO (Option TextPrintLink) := do
  if row == [-1] then return none
  let used :: row := row | throw (IO.userError "missing link flag")
  let (name, row) ← field row
  let (url, _) ← field row
  return some ⟨name.map UInt8.ofBitVec, url.map UInt8.ofBitVec, used == 1⟩

def main : IO Unit := runTuple fun row => do
  let [present :: doc :: width :: settings, blocks, links] := row.splitOn (-9) |
    throw (IO.userError "missing document modes")
  let (lead, row) ← field settings
  let (code, _) ← field row
  let blocks ← ((blocks.splitOn (-8)).drop 1).mapM block
  let links ← ((links.splitOn (-8)).drop 1).mapM link
  let options := if present == 0 then none
    else some ⟨lead.map UInt8.ofBitVec, code.map UInt8.ofBitVec, width⟩
  return match printerText options (if doc == 0 then none else some ⟨blocks, links⟩) with
    | .error () => "panic"
    | .ok none => "nil"
    | .ok (some bytes) => "ok:" ++ String.intercalate "," (bytes.map (toString ∘ UInt8.toNat))
