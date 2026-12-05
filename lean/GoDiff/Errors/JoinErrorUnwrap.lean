import GoDiff.Math.Bits.Tuple
import GoLean.Errors.JoinErrorUnwrap

open GoLean.Errors

def main : IO Unit := runTuple fun row => do
  let receiver ← match row with
    | [0] => pure JoinReceiver.nilPointer
    | [1] => pure (.header none)
    | 2 :: capacity :: ids =>
      pure (.header (some ⟨1, capacity.toNat, ids.map fun id =>
        if id == 0 then none else some id.toNat⟩))
    | _ => throw (IO.userError "expected receiver tag, capacity, and slots")
  return match joinErrorUnwrap receiver with
    | none => "panic"
    | some none => "nil"
    | some (some slice) =>
      s!"slice {slice.backing} {slice.capacity}" ++ String.join (slice.slots.map fun slot =>
        " " ++ toString (slot.getD 0))
