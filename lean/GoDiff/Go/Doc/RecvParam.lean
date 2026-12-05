import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.RecvParam

open GoLean.Go.Doc

def main : IO Unit := runTuple fun row => do
  let expr ← match row with
    | [0] => pure RecvParamExpr.other
    | [1] => pure (.ident none)
    | 2 :: bytes =>
      let name ← bytes.mapM (wordInput 8)
      pure (.ident (some (name.map BitVec.toNat)))
    | _ => throw (IO.userError "invalid receiver parameter profile")
  match recvParam expr with
  | .error () => return "panic"
  | .ok name => return "name:" ++ String.intercalate "," (name.map toString)
