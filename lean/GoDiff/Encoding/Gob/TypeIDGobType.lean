import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Gob.TypeIDGobType

def main : IO Unit := runTuple fun row => do
  let id :: codes := row | throw (IO.userError "expected receiver ID and registry slots")
  let table := codes.map fun code => if code < 0 then none else some code.toNat
  return (GoLean.Encoding.Gob.gobTypeForID table id).elim "-1" toString
