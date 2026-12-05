import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.Comment.Markers

open GoLean.Go.Doc.Comment

private def render : Unit × Option Bool → String
  | ((), none) => "return 0"
  | ((), some false) => "return 1"
  | ((), some true) => "return 2"

private def valueResult (operation : Bool → Unit × Bool) (receiver : Bool) : String :=
  let (result, unchanged) := operation receiver
  render (result, some unchanged)

def main : IO Unit := runTuple fun row => do
  let [operation, category] := row | throw (IO.userError "expected marker and receiver category")
  let receiver := if category == 0 then none else some (category == 2)
  match operation with
  | 0 => return valueResult plainText (category == 2)
  | 1 => return valueResult italicText (category == 2)
  | 2 => return render (linkText receiver)
  | 3 => return render (docLinkText receiver)
  | 4 => return render (codeBlock receiver)
  | 5 => return render (headingBlock receiver)
  | 6 => return render (listBlock receiver)
  | 7 => return render (paragraphBlock receiver)
  | _ => throw (IO.userError "unknown marker")
