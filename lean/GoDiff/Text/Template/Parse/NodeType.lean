import GoDiff.Math.Bits.Tuple
import GoLean.Text.Template.Parse.NodeType

def main : IO Unit := runTuple fun row => do
  let [nodeType] := row | throw (IO.userError "expected one signed receiver")
  return s!"{GoLean.Text.Template.Parse.nodeTypeType nodeType} {GoLean.Text.Template.Parse.posPosition nodeType}"
