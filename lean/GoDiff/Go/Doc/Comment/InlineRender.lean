import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.Comment.InlineRender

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

private def dump (bytes : List (BitVec 8)) : String :=
  String.join (bytes.map (fun b => " " ++ toString b.toNat))

def main : IO Unit := runTuple fun row => do
  let md :: printer :: hasBuffer :: unread :: raw := row |
    throw (IO.userError "missing writer fixture")
  let (initial, raw) ← readBytes raw
  let (plain, markdown, _) ← trees raw.length raw
  if md == 0 then
    match oneLongLine (printer != 0) (if hasBuffer == 1 then some initial else none) plain with
    | none => return "panic"
    | some none => return "nil"
    | some (some text) => return "ok" ++ dump text
  else
    let callback := match printer with
      | 2 => some fun _ => some []
      | 3 => some fun arg => arg.map fun target => [40] ++ target.name ++ [41]
      | 4 => some fun _ => none
      | _ => none
    let configuration := if printer == 0 then none else some (DocLinkPrinter.mk [] callback)
    let buffer := if hasBuffer == 1 then some (MarkdownBuffer.mk initial (unread == 1)) else none
    let (panicked, observed) := rawText configuration buffer markdown
    let tag := if panicked then "panic" else "ok"
    match observed with
    | none => return tag ++ " nil"
    | some out =>
      return s!"{tag} {if out.canUnreadByte then 1 else 0}" ++ dump out.bytes
