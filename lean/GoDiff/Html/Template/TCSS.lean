import GoDiff.Math.Bits.Tuple
import GoLean.Html.Template.TCSS

def main : IO Unit := runTuple fun row => do
  let _ :: bytes := row | throw (IO.userError "expected CSS fixture")
  let (state, consumed) := GoLean.Html.Template.tCSS (bytes.map Int.toNat)
  return s!"{state} {consumed}"
