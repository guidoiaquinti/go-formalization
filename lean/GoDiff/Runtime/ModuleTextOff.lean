import GoDiff.Math.Bits.Tuple
import GoLean.Runtime.ModuleTextOff

open GoLean.Runtime.ModuleTextAddr (Section)
open GoLean.Runtime.ModuleTextOff (textOff)

private def parseSections : List Int → IO (List Section)
  | [] => pure []
  | start :: stop :: base :: rest => do
      return ⟨start.toNat, stop.toNat, base.toNat⟩ :: (← parseSections rest)
  | _ => throw (IO.userError "incomplete text section")

def main : IO Unit := runTuple fun row => do
  let base :: pc :: sections := row
    | throw (IO.userError "incomplete text offset profile")
  return match textOff base.toNat pc.toNat (← parseSections sections) with
  | none => "0:false"
  | some offset => s!"{offset}:true"
