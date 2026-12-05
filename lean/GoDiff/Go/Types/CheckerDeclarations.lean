import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.CheckerDeclarations

open GoLean.Go.Types.CheckerDeclarations

def main : IO Unit := runTuple fun row => do
  match row with
  | [0, kind, n] => pure (checkerObjDecl kind.toNat n)
  | [1, active, prior, target] => pure (checkerAddDeclDep (active == 1) prior.toNat target.toNat)
  | _ => throw (IO.userError "incomplete checker declaration profile")
