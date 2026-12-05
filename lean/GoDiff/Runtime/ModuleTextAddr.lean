import GoDiff.Math.Bits.Tuple
import GoLean.Runtime.ModuleTextAddr

open GoLean.Runtime.ModuleTextAddr

private def parseSections : List Int → IO (List Section)
  | [] => pure []
  | start :: stop :: base :: rest => do
      return ⟨start.toNat, stop.toNat, base.toNat⟩ :: (← parseSections rest)
  | _ => throw (IO.userError "incomplete text section")

def main : IO Unit := runTuple fun row => do
  let base :: offset :: sections := row
    | throw (IO.userError "incomplete text address profile")
  return toString (textAddr base.toNat offset.toNat (← parseSections sections))
