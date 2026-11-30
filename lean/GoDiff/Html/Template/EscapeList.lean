import GoDiff.Math.Bits.Tuple
import GoLean.Html.Template.EscapeList

open GoLean.Html.Template

def main : IO Unit := runTuple fun row => do
  let initial :: nodes := row | throw (IO.userError "expected state and nodes")
  let step (c : Int × Int) (node : Int) :=
    if node == 0 then c else (30, node)
  let (state, jump) := escapeList step (fun c => c.1 == 30) (initial, 0) nodes
  return s!"{state} {jump}"
