import GoDiff.Math.Bits.Tuple
import GoLean.Runtime.RawFunctionInfo

open GoLean.Runtime.FindModuleData (Module)
open GoLean.Runtime.RawFunctionInfo (funcInfo)

private def parseWindows : List Int → IO (List Module)
  | [] => pure []
  | low :: high :: identity :: rest => do
    return ⟨low.toNat, high.toNat, identity.toNat⟩ :: (← parseWindows rest)
  | _ => throw (IO.userError "incomplete PC table window")

def main : IO Unit := runTuple fun row => do
  let address :: windows := row | throw (IO.userError "missing function descriptor address")
  let (result, owner) := funcInfo address.toNat (← parseWindows windows)
  return s!"{result}:{owner.getD 0}"
