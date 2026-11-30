import GoLean.Html.Template.JSContext
import GoDiff.Math.Bits.Tuple

open GoLean.Html.Template.JSContext

def main : IO Unit := runTuple fun row => do
  let previous :: rune :: bytes := row | throw (IO.userError "expected context, rune, and text")
  let previous ← wordInput 8 previous
  let input ← bytes.mapM (fun byte => (·.toNat) <$> wordInput 8 byte)
  let context := nextJSCtx input previous
  return s!"{context.toNat} {isJSIdentPart rune} {isJSType input} {jsCtxString previous}"
