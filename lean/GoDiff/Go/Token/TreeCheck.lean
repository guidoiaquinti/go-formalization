import GoDiff.Math.Bits.Tuple
import GoLean.Go.Token.TreeCheck

open GoLean.Go.Token

def main : IO Unit := runTuple fun row => do
  let [op, left, right, height, balance] := row | throw (IO.userError "expected five integers")
  if op = 0 then return match nodeCheck left.toNat right.toNat with | () => "ok"
  let child (value : Int) := if value = -1 then none else some value
  return nodeCheckBalance (child left) (child right) height balance
