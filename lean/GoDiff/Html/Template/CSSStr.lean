import GoDiff.Math.Bits.Tuple
import GoLean.Html.Template.CSSStr

open GoLean.Html.Template

def main : IO Unit := runTuple fun row => do
  let mode :: bytes := row | throw (IO.userError "expected CSS string state")
  match tCSSStr {state := BitVec.ofInt 8 mode} (bytes.map Int.toNat) with
  | none => return "panic"
  | some (ctx, consumed) => return s!"{ctx.state.toNat} {ctx.urlPart.toNat} {consumed}"
