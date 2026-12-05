import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.Comment.LineLayout

open GoLean.Go.Doc.Comment

private def render (bytes : List UInt8) : String :=
  String.intercalate "," ("0" :: bytes.map (fun byte => toString byte.toNat))

def main : IO Unit := runTuple fun row => do
  let present :: data := row | throw (IO.userError "expected buffer presence and bytes")
  let bytes ← data.mapM fun byte => return (← wordInput 8 byte).toNat.toUInt8
  let buffer := if present == 0 then none else some bytes
  return String.intercalate "|" [
    toString (indented bytes), render (leadingSpace bytes),
    (writeNL buffer).elim "panic" render, (wrapPenalty bytes).elim "panic" toString]
