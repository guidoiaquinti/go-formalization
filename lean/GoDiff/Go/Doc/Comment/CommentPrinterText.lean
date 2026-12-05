import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.Comment.CommentPrinterText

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

def main : IO Unit := runTuple fun row => do
  let receiver :: buffer :: canUnread :: row := row | throw (IO.userError "missing printer mode")
  let (padding, row) ← field row
  let (initial, row) ← field row
  let (body, rest) ← text row.length row
  if !rest.isEmpty then throw (IO.userError "extra text data")
  let out := if buffer == 0 then none else some ⟨initial, canUnread == 1⟩
  let result := commentPrinterText (receiver == 1) out padding body
  let status := if result.panicked then "panic" else "ok"
  match result.buffer with
  | none => return status ++ ":nil"
  | some out =>
    let bytes := String.intercalate "," (out.content.map (toString ∘ UInt8.toNat))
    return status ++ (if out.canUnreadByte then ":1:" else ":0:") ++ bytes
