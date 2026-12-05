import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.Comment.MarkdownPrinterText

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

def main : IO Unit := runTuple fun row => do
  let mode :: output :: unread :: raw := row | throw (IO.userError "missing Markdown fixture")
  let (initial, raw) ← readBytes raw
  let (_, markdown, rest) ← trees raw.length raw
  if !rest.isEmpty then throw (IO.userError "unexpected Markdown fixture suffix")
  let callback := match mode with
    | 2 => some fun _ => some []
    | 3 => some fun arg => arg.map fun target => [40] ++ target.name ++ [41]
    | 4 => some fun _ => none
    | _ => none
  let configuration := if mode == 5 then none else some (DocLinkPrinter.mk [] callback)
  let receiver := if mode == 0 then none else some configuration
  let out := if output == 2 then .scratch else .separate
    (if output == 0 then none else some ⟨initial, unread == 1⟩)
  let result := mdPrinterText receiver out markdown
  return String.intercalate "|" [
    if result.panicked then "panic" else "ok", printBuffer result.scratch, printBuffer result.output]
