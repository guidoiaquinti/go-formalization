import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.Comment.HTMLPrinterBlock

open GoLean.Go.Doc.Comment

private def parsedText (raw : List Int) : IO HTMLBlockText :=
  ((raw.splitOn (-2)).drop 1).mapM fun part => do
    let flag :: bytes := part | throw (IO.userError "missing inline tag")
    let bytes ← bytes.mapM (wordInput 8)
    return if flag == 0 then .plain bytes else .italic bytes

private def parsedItem (raw : List Int) : IO HTMLBlockItem := do
  let number :: paragraphs := raw.splitOn (-3) | throw (IO.userError "missing list number")
  let bytes ← number.mapM (wordInput 8)
  let paragraphs ← paragraphs.mapM parsedText
  return ⟨bytes.map (UInt8.ofNat ∘ BitVec.toNat), paragraphs⟩

def main : IO Unit := runTuple fun row => do
  let kind :: tight :: level :: size :: tail := row |
    throw (IO.userError "missing block header")
  if size < 0 || tail.length < size.toNat then throw (IO.userError "invalid prefix length")
  let prefixBytes ← (tail.take size.toNat).mapM (wordInput 8)
  let raw := tail.drop size.toNat
  let block ← match kind with
    | 0 => pure (.fallback ([60, 110, 105, 108, 62]))
    | 1 => .paragraph <$> parsedText raw
    | 2 => do
      let length :: tail := raw | throw (IO.userError "missing heading ID")
      if length < 0 || tail.length < length.toNat then throw (IO.userError "invalid heading ID")
      let id ← (tail.take length.toNat).mapM (wordInput 8)
      let body ← parsedText (tail.drop length.toNat)
      pure (.heading body id)
    | 3 => .code <$> raw.mapM (wordInput 8)
    | _ => do
      let force :: items := raw | throw (IO.userError "missing list spacing tag")
      let first :: rest ← ((items.splitOn (-4)).drop 1).mapM parsedItem
        | throw (IO.userError "empty list")
      pure (.list first rest (force == 1))
  let (bytes, after) := htmlPrinterBlock prefixBytes (tight == 1) level block
  return s!"{after}:{String.intercalate "," (bytes.map (toString ∘ BitVec.toNat))}"
