import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Coverage.MergeMode

open GoLean.Internal.Coverage.Cmerge

private def render (state : ModeState) : String :=
  s!"{mode state} {granularity state} {state.policy} {state.overflow}"

def main : IO Unit := runTuple fun row => do
  let [oldMode,oldGran,newMode,newGran,policy,overflow] := row
    | throw (IO.userError "expected modes, granularities, policy and overflow")
  let initial : ModeState := ⟨oldMode.toNat,oldGran.toNat,0,overflow != 0⟩
  let configured := setModeMergePolicy initial policy.toNat
  let (next,error) := setModeAndGranularity configured newMode.toNat newGran.toNat
  return s!"{render initial} / {render configured} / {error} {render next} / {render (resetModeAndGranularity next)}"
