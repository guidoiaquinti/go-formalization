import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.Comment.TextPrinterText

open GoLean.Go.Doc.Comment

private def field (row : List Int) : IO (List (BitVec 8) × List Int) := do
  let size :: rest := row | throw (IO.userError "missing field size")
  if size < 0 || rest.length < size.toNat then throw (IO.userError "invalid field size")
  return (← (rest.take size.toNat).mapM (wordInput 8), rest.drop size.toNat)

private def text : Nat → List Int → IO (HeadingText × List Int)
  | fuel + 1, kind :: row => do
    if kind == 0 then return (.empty, row)
    if kind == 1 || kind == 2 then
      let (bytes, row) ← field row
      let (rest, row) ← text fuel row
      return (if kind == 1 then .plain bytes rest else .italic bytes rest, row)
    if kind == 3 || kind == 4 then
      let (body, row) ← text fuel row
      let (rest, row) ← text fuel row
      return (if kind == 3 then .link body rest else .docLink body rest, row)
    let (rest, row) ← text fuel row
    return (.ignored rest, row)
  | _, _ => throw (IO.userError "truncated text")

private def wire (bytes : List UInt8) : String :=
  String.intercalate "," (bytes.map (toString ∘ UInt8.toNat))

def main : IO Unit := runTuple fun row => do
  let present :: buffer :: width :: row := row | throw (IO.userError "missing printer mode")
  let (lead, row) ← field row
  let (indent, row) ← field row
  let (scratch, row) ← field row
  let (output, row) ← field row
  let (body, rest) ← text row.length row
  if !rest.isEmpty then throw (IO.userError "extra text data")
  let printer := if present == 0 then none else
    some ⟨lead.map UInt8.ofBitVec, width, scratch.map UInt8.ofBitVec⟩
  let output := if buffer == 0 then none else some (output.map UInt8.ofBitVec)
  let result := textPrinterText printer output (indent.map UInt8.ofBitVec) body
  return (if result.panicked then "panic" else "ok") ++ ":" ++
    (result.printer.map (wire ∘ PlainTextPrinter.long)).getD "nil" ++ ":" ++
    (result.output.map wire).getD "nil"
