import GoLean.Compiler.TypeObjectLinks
import GoDiff.Math.Bits.Tuple

open GoLean.Compiler.TypeObjectLinks

def main : IO Unit := runTuple fun row => do
  let [object, underlying, symbol, position] := row
    | throw (IO.userError "expected four metadata tokens")
  let optional (token : Int) := if token == 0 then none else some token.toNat
  let metadata : TypeView := ⟨(optional object).map (fun id => ⟨id, optional symbol, position.toNat⟩),
    optional underlying⟩
  let (s, sCalls) := getSym metadata
  let (p, pCalls) := getPos metadata
  return s!"{(getObj metadata).getD 0}/{(getUnderlying metadata).getD 0}/{s.getD 0}:{sCalls}/{p}:{pCalls}"
