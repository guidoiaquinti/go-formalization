import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.Comment.MarkdownPrinterBlock

open GoLean.Go.Doc.Comment

private def bytes (raw : List Int) : IO (List (BitVec 8)) :=
  raw.mapM (wordInput 8)

private def readBytes (row : List Int) : IO (List (BitVec 8) × List Int) := do
  let size :: rest := row | throw (IO.userError "missing field size")
  return (← bytes (rest.take size.toNat), rest.drop size.toNat)

private def trees : Nat → List Int → IO (HeadingText × MarkdownText × List Int)
  | 0, _ => throw (IO.userError "invalid tree")
  | fuel + 1, row => do
    let kind :: rest := row | throw (IO.userError "missing node")
    if kind == 0 then return (.empty, .empty, rest)
    if kind == 5 then
      let (plain, markdown, after) ← trees fuel rest
      return (.ignored plain, .ignored markdown, after)
    let (value, rest) ← readBytes rest
    if kind == 1 || kind == 2 then
      let (plain, markdown, after) ← trees fuel rest
      if kind == 1 then return (.plain value plain, .plain value markdown, after)
      return (.italic value plain, .italic value markdown, after)
    let (plainBody, body, rest) ← trees fuel rest
    let (plainRest, markdown, after) ← trees fuel rest
    if kind == 3 then return (.link plainBody plainRest, .link value body markdown, after)
    let target : LinkTarget := ⟨[], [], value.map (fun b => UInt8.ofNat b.toNat)⟩
    return (.docLink plainBody plainRest, .docLink target body markdown, after)

private def printBuffer : Option MarkdownBuffer → String
  | none => "nil"
  | some buffer =>
    (if buffer.canUnreadByte then "1:" else "0:") ++
      String.intercalate "," (buffer.bytes.map (toString ∘ BitVec.toNat))

private def paragraphs : Nat → List Int → IO (List (Option MarkdownText) × List Int)
  | 0, row => pure ([], row)
  | n + 1, tag :: row => do
    let (body, row) ← if tag == 1 then do
      let (_, body, row) ← trees row.length row
      pure (some body, row)
      else pure (none, row)
    let (rest, row) ← paragraphs n row
    return (body :: rest, row)
  | _, _ => throw (IO.userError "incomplete paragraphs")

private def items : Nat → List Int → IO (List (Option MarkdownListItem) × List Int)
  | 0, row => pure ([], row)
  | n + 1, tag :: row => do
    let (item, row) ← if tag == 1 then do
      let (number, row) ← readBytes row
      let count :: row := row | throw (IO.userError "missing paragraph count")
      let (paragraphs, row) ← paragraphs count.toNat row
      pure (some ⟨number, paragraphs⟩, row)
      else pure (none, row)
    let (rest, row) ← items n row
    return (item :: rest, row)
  | _, _ => throw (IO.userError "incomplete items")

private def readBlock (row : List Int) : IO (MarkdownBlock × List Int) := do
  let tag :: row := row | throw (IO.userError "missing block tag")
  match tag with
  | -1 => return (.paragraph none, row)
  | -2 => return (.heading none none, row)
  | -3 => return (.code none, row)
  | -4 => return (.list none false, row)
  | 1 =>
    let (_, body, row) ← trees row.length row
    return (.paragraph (some body), row)
  | 2 =>
    let valid :: row := row | throw (IO.userError "missing heading ID status")
    let (id, row) ← readBytes row
    let (_, body, row) ← trees row.length row
    return (.heading (some body) (if valid == 1 then some id else none), row)
  | 3 =>
    let (body, row) ← readBytes row
    return (.code (some body), row)
  | 4 =>
    let force :: count :: row := row | throw (IO.userError "incomplete list")
    let (items, row) ← items count.toNat row
    return (.list (some items) (force == 1), row)
  | _ =>
    let (name, row) ← readBytes row
    return (.fallback name, row)

def main : IO Unit := runTuple fun row => do
  let mode :: output :: unread :: scratchUnread :: raw := row |
    throw (IO.userError "missing Markdown block fixture")
  let (initial, raw) ← readBytes raw
  let (scratch, raw) ← readBytes raw
  let (lead, raw) ← readBytes raw
  let (block, rest) ← readBlock raw
  if !rest.isEmpty then throw (IO.userError "unexpected fixture suffix")
  let callback := match mode with
    | 2 => some fun _ => some []
    | 3 => some fun arg => arg.map fun target => [40] ++ target.name ++ [41]
    | 4 => some fun _ => none
    | _ => none
  let config := if mode == 5 then none else some (DocLinkPrinter.mk [] callback)
  let printer := if mode == 0 then none else some ⟨config, lead, ⟨scratch, scratchUnread == 1⟩⟩
  let out := if output == 2 then .scratch else .separate
    (if output == 0 then none else some ⟨initial, unread == 1⟩)
  let result := mdPrinterBlock printer out block
  return String.intercalate "|" [if result.panicked then "panic" else "ok",
    printBuffer (result.printer.map (·.scratch)), printBuffer result.output]
