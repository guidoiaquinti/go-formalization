import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.Comment.Escape

open GoLean.Go.Doc.Comment

def main : IO Unit := runTuple fun row => do
  let md :: receiver :: buffer :: unread :: size :: bytes := row |
    throw (IO.userError "missing escape fixture fields")
  let prefixBytes ← (bytes.take size.toNat).mapM (wordInput 8)
  let text ← (bytes.drop size.toNat).mapM (wordInput 8)
  let out := if buffer == 1 then some (MarkdownBuffer.mk prefixBytes (unread == 1)) else none
  let escape := if md == 1 then mdPrinterEscape else htmlPrinterEscape
  match escape (receiver == 1) out text with
  | none => return "panic"
  | some state =>
    return s!"ok {if state.canUnreadByte then 1 else 0}" ++
      String.join (state.bytes.map fun b => " " ++ toString b.toNat)
