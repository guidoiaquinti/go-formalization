import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.Comment.HTMLRender

open GoLean.Go.Doc.Comment

private def field (raw : List Int) : IO (List Int × List Int) := do
  let size :: rest := raw | throw (IO.userError "missing field length")
  if size < 0 || rest.length < size.toNat then throw (IO.userError "invalid field length")
  return (rest.take size.toNat, rest.drop size.toNat)

private def bytes (raw : List Int) : IO (List (BitVec 8)) :=
  raw.mapM (wordInput 8)

private def parseText : Nat → List Int → IO HTMLText
  | _, [] => pure .empty
  | 0, _ => throw (IO.userError "invalid text nesting")
  | fuel + 1, kind :: raw => do
    let (payload, tail) ← field raw
    let first ← match kind with
      | 0 => pure .empty
      | 1 => .plain <$> bytes payload
      | 2 => .italic <$> bytes payload
      | 3 | 4 => do
        let (url, body) ← field payload
        let url ← bytes url
        let body ← parseText fuel body
        pure (if kind == 3 then .link url body else .docLink url body)
      | _ => throw (IO.userError "invalid inline tag")
    return .join first (← parseText fuel tail)

private def blockText (raw : List Int) : IO HTMLBlockText :=
  ((raw.splitOn (-2)).drop 1).mapM fun part => do
    let flag :: body := part | throw (IO.userError "missing block inline tag")
    let body ← bytes body
    return if flag == 0 then .plain body else .italic body

private def blockItem (raw : List Int) : IO HTMLBlockItem := do
  let number :: paragraphs := raw.splitOn (-3) | throw (IO.userError "missing list number")
  let number ← bytes number
  return ⟨number.map (UInt8.ofNat ∘ BitVec.toNat), ← paragraphs.mapM blockText⟩

private def block (raw : List Int) : IO HTMLBlock := do
  let kind :: raw := raw | throw (IO.userError "missing block tag")
  match kind with
  | 0 => return .fallback [60, 110, 105, 108, 62]
  | 1 => .paragraph <$> blockText raw
  | 2 => do
    let (id, body) ← field raw
    return .heading (← blockText body) (← bytes id)
  | 3 => .code <$> bytes raw
  | 4 => do
    let force :: items := raw | throw (IO.userError "missing list spacing tag")
    let first :: rest ← ((items.splitOn (-5)).drop 1).mapM blockItem
      | throw (IO.userError "empty list")
    return .list first rest (force == 1)
  | _ => throw (IO.userError "invalid block tag")

private def wire (output : List (BitVec 8)) : String :=
  "bytes:" ++ String.intercalate "," (output.map (toString ∘ BitVec.toNat))

def main : IO Unit := runTuple fun row => do
  match row with
  | 0 :: raw =>
    let (prefixBytes, body) ← field raw
    return wire (htmlPrinterText (← bytes prefixBytes) (← parseText body.length body))
  | 1 :: level :: blocks =>
    let document ← ((blocks.splitOn (-4)).drop 1).mapM block
    return (printerHTML level document).elim "nil" wire
  | _ => throw (IO.userError "missing html render mode")
