import GoDiff.Math.Bits.Tuple
import GoLean.Runtime.FindModuleData

open GoLean.Runtime.FindModuleData

private def parseModules (identity : Nat) : List Int → IO (List Module)
  | [] => pure []
  | low :: high :: rest => do
    return ⟨low.toNat, high.toNat, identity⟩ :: (← parseModules (identity + 1) rest)
  | _ => throw (IO.userError "incomplete module address range")

def main : IO Unit := runTuple fun row => do
  let pc :: ranges := row | throw (IO.userError "missing program counter")
  return toString ((findModule pc.toNat (← parseModules 1 ranges)).getD 0)
