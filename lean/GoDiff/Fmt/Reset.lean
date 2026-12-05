import GoDiff.Math.Bits.Tuple
import GoLean.Fmt.Reset

open GoLean.Fmt

private def snapshot (state : ResetState) : String :=
  let fields := [toString state.buffer, toString state.flags, toString state.width,
    toString state.precision]
  String.intercalate "," (fields ++ state.scratch.map toString)

def main : IO Unit := runTuple fun row => do
  let old :: replacement :: flags :: width :: precision :: scratch := row
    | throw (IO.userError "expected fmt reset state")
  let state : ResetState := ⟨old.toNat, flags.toNat, width, precision, scratch.map Int.toNat⟩
  return snapshot (clearflags state) ++ "|" ++ snapshot (init state replacement.toNat)
