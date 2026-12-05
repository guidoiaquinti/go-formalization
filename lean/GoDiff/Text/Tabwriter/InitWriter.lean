import GoDiff.Math.Bits.Tuple
import GoLean.Text.Tabwriter.InitWriter

open GoLean.Text.Tabwriter

private def render (result : Option (WriterConfig × ResetState × LineSlot)) : String :=
  match result with
  | none => "panic"
  | some (config, state, slot) =>
    let pads := String.intercalate "," (config.padBytes.map toString)
    s!"{config.output} {config.minWidth} {config.tabWidth} {config.padding} {pads} {config.flags} {state.bufferLength} {state.bufferCapacity} {state.pos} {state.cell.size} {state.cell.width} {state.cell.htab} {state.closer} {state.lineCount} {slot.capacity} {slot.reused} {state.widthsLength} {state.widthsCapacity}"

def main : IO Unit := runTuple fun row => do
  let [output, minWidth, tabWidth, padding, pad, flags] := row
    | throw (IO.userError "expected output identity and formatting configuration")
  let old := ResetState.mk 2 4 1 ⟨2, 1, true⟩ 255 1 (some 3) 2 5
  return s!"{render (initWriter old output.toNat minWidth tabWidth padding pad.toNat flags.toNat)}|{render (newWriter output.toNat minWidth tabWidth padding pad.toNat flags.toNat)}"
