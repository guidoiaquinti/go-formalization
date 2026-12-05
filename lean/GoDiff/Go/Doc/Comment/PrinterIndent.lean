import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.Comment.PrinterIndent

open GoLean.Go.Doc.Comment

def main : IO Unit := runTuple fun row => do
  let receiver :: buffer :: canUnread :: npre :: npad :: raw := row |
    throw (IO.userError "missing indentation fixture fields")
  let bytes ← raw.mapM fun i => return UInt8.ofNat (← wordInput 8 i).toNat
  let content := bytes.take npre.toNat
  let padding := (bytes.drop npre.toNat).take npad.toNat
  let text := bytes.drop (npre.toNat + npad.toNat)
  let out := if buffer == 1 then some (IndentBuffer.mk content (canUnread == 1)) else none
  match printerIndent (receiver == 1) out padding text with
  | none => return "panic"
  | some none => return "nil"
  | some (some b) =>
    let unread := if b.canUnreadByte then "1" else "0"
    return "buffer " ++ unread ++ String.join (b.content.map fun c => " " ++ toString c.toNat)
