import GoDiff.Math.Bits.Tuple
import GoLean.Html.Template.JSTmpl

def main : IO Unit := runTuple fun row => do
  let depth :: bytes := row | throw (IO.userError "expected brace-depth fixture")
  let (status, consumed, nextDepth) :=
    GoLean.Html.Template.tJSTmpl (if depth == 0 then [] else [3]) (bytes.map Int.toNat)
  return s!"{status} {consumed} {nextDepth.length}"
