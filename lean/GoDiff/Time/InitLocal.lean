import GoLean.Time.InitLocal
import GoDiff.Math.Bits.Tuple

open GoLean.Time

def main : IO Unit := runTuple fun row => do
  let present :: found :: offset :: prior :: raw := row |
    throw (IO.userError "expected TZ and backend state")
  let tz := if present == 0 then none else some (raw.map Int.toNat)
  let loaded := if found == 0 then none else some offset
  let state := initLocal tz loaded ⟨[], prior⟩
  return s!"{String.intercalate "," (state.name.map toString)}|{state.epochOffset}"
