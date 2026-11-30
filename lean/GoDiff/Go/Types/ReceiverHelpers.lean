import GoLean.Go.Types.ReceiverHelpers
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Types.ReceiverHelpers

private def fixtures : List View :=
  [⟨0,none,.panics⟩, ⟨1,none,.nonPointer⟩, ⟨2,none,.nonPointer⟩,
   ⟨3,some (.nonStruct 1),.pointer (.nonStruct 1)⟩,
   ⟨4,some (.structureType 2),.pointer (.structureType 2)⟩,
   ⟨5,some (.structureType 2),.pointer (.structureType 2)⟩,
   ⟨6,none,.pointer (.structureType 2)⟩, ⟨7,none,.nilPointer⟩,
   ⟨8,some .invalid,.pointer .invalid⟩, ⟨9,none,.nonPointer⟩,
   ⟨10,none,.panics⟩, ⟨11,some (.structureType 12),.pointer (.structureType 12)⟩,
   ⟨12,none,.nonPointer⟩, ⟨13,none,.nilPointer⟩]

def main : IO Unit := runTuple fun row => do
  let [which, signature, fallback] := row | throw (IO.userError "invalid receiver fixture")
  let some v := fixtures[which.toNat]? | throw (IO.userError "unknown type descriptor")
  let (id, ptr) := deref v
  let isptr := (isPointer v).map toString |>.getD "panic"
  let ds := (derefStructPtr v).map toString |>.getD "panic"
  let recv := hasPtrRecv (if signature == 3 then some v else none) (fallback != 0)
  return s!"{id}:{ptr}|{isptr}|{ds}|{recv}"
