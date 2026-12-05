import GoDiff.Math.Bits.Tuple
import GoLean.Text.Tabwriter.EscapeWidth

open GoLean.Text.Tabwriter

private def render (result : Option WidthState) : String :=
  match result with
  | none => "panic"
  | some state => s!"{state.width} {state.pos} {state.closer}"

def main : IO Unit := runTuple fun row => do
  let bits :: width :: pos :: closer :: strip :: bytes := row
    | throw (IO.userError "expected writer state and buffer")
  let state := WidthState.mk width pos closer.toNat
  let buffer := bytes.map Int.toNat
  return s!"{render (updateWidth bits.toNat state buffer)}|{render (endEscape bits.toNat (strip != 0) state buffer)}"
