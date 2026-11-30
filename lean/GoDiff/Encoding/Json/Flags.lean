import GoLean.Encoding.Json.Flags
import GoDiff.Math.Bits.Tuple

open GoLean.Encoding.Json

private def describe (f : Flags) : String := s!"{f.presence.toNat}:{f.values.toNat}"

def main : IO Unit := runTuple fun row => do
  let [presence, values, sourcePresence, sourceValues, mask] := row |
    throw (IO.userError "expected destination and source flag words and a mask")
  let state : Flags := ⟨BitVec.ofInt 64 presence, BitVec.ofInt 64 values⟩
  let source : Flags := ⟨BitVec.ofInt 64 sourcePresence, BitVec.ofInt 64 sourceValues⟩
  let mask := BitVec.ofInt 64 mask
  match boolsJSONOptions mask with
  | () => return s!"unit|{describe (flagsJoin state source)}|{describe (flagsSet state mask)}|{flagsGet state mask}|{flagsHas state mask}|{describe (flagsClear state mask)}"
