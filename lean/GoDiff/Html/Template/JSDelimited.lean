import GoDiff.Math.Bits.Tuple
import GoLean.Html.Template.JSDelimited

def main : IO Unit := runTuple fun row => do
  let mode :: bytes := row | throw (IO.userError "expected JS delimiter mode")
  let (status, consumed) := GoLean.Html.Template.tJSDelimited mode.toNat (bytes.map Int.toNat)
  return s!"{status} {consumed}"
