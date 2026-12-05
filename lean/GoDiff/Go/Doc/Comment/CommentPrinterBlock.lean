import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.Comment.CommentPrinterBlock

open GoLean.Go.Doc.Comment

private def field (row : List Int) : IO (List UInt8 × List Int) := do
  let size :: rest := row | throw (IO.userError "missing field size")
  if size < 0 || rest.length < size.toNat then throw (IO.userError "invalid field size")
  return ((← (rest.take size.toNat).mapM (wordInput 8)).map UInt8.ofBitVec, rest.drop size.toNat)

private def text : Nat → List Int → IO (CommentText × List Int)
  | fuel + 1, kind :: row => do
    if kind == 0 then return (.empty, row)
    if kind == 1 || kind == 2 then
      let (bytes, row) ← field row
      let (rest, row) ← text fuel row
      return (if kind == 1 then .plain bytes rest else .italic bytes rest, row)
    if kind == 3 || kind == 4 || kind == 5 then
      let (body, row) ← text fuel row
      let (rest, row) ← text fuel row
      return (if kind == 5 then .docLink body rest else .link (kind == 3) body rest, row)
    let (rest, row) ← text fuel row
    return (if kind == 6 then .nilLink rest else if kind == 7 then .nilDocLink rest else .ignored rest, row)
  | _, _ => throw (IO.userError "truncated text")

private def paragraphs : Nat → List Int → IO (List (Option CommentText) × List Int)
  | 0, row => pure ([], row)
  | n + 1, tag :: row => do
    let (body, row) ← if tag == 1 then do
      let (body, row) ← text row.length row
      pure (some body, row)
      else pure (none, row)
    let (rest, row) ← paragraphs n row
    return (body :: rest, row)
  | _, _ => throw (IO.userError "incomplete paragraphs")

private def items : Nat → List Int → IO (List (Option CommentListItem) × List Int)
  | 0, row => pure ([], row)
  | n + 1, tag :: row => do
    let (item, row) ← if tag == 1 then do
      let (number, row) ← field row
      let count :: row := row | throw (IO.userError "missing paragraph count")
      let (paragraphs, row) ← paragraphs count.toNat row
      pure (some ⟨number, paragraphs⟩, row)
      else pure (none, row)
    let (rest, row) ← items n row
    return (item :: rest, row)
  | _, _ => throw (IO.userError "incomplete items")

private def readBlock (row : List Int) : IO (CommentBlock × List Int) := do
  let tag :: row := row | throw (IO.userError "missing block tag")
  match tag with
  | -1 => return (.paragraph none, row)
  | -2 => return (.heading none, row)
  | -3 => return (.code none, row)
  | -4 => return (.list none false, row)
  | 1 | 2 =>
    let (body, row) ← text row.length row
    return (if tag == 1 then .paragraph (some body) else .heading (some body), row)
  | 3 =>
    let (body, row) ← field row
    return (.code (some body), row)
  | 4 =>
    let force :: count :: row := row | throw (IO.userError "incomplete list")
    let (items, row) ← items count.toNat row
    return (.list (some items) (force == 1), row)
  | _ =>
    let (name, row) ← field row
    return (.fallback name, row)

def main : IO Unit := runTuple fun row => do
  let receiver :: buffer :: canUnread :: row := row | throw (IO.userError "missing printer mode")
  let (initial, row) ← field row
  let (body, rest) ← readBlock row
  if !rest.isEmpty then throw (IO.userError "extra text data")
  let out := if buffer == 0 then none else some ⟨initial, canUnread == 1⟩
  let result := commentPrinterBlock (receiver == 1) out body
  let status := if result.panicked then "panic" else "ok"
  match result.buffer with
  | none => return status ++ ":nil"
  | some out =>
    let bytes := String.intercalate "," (out.content.map (toString ∘ UInt8.toNat))
    return status ++ (if out.canUnreadByte then ":1:" else ":0:") ++ bytes
