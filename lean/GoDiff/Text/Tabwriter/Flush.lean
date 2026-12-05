import GoDiff.Math.Bits.Tuple
import GoLean.Text.Tabwriter.Flush

open GoLean.Text.Tabwriter

private def render (outcome : FlushOutcome) : String :=
  let calls := outcome.writes.map fun part => String.intercalate "," (part.map toString)
  let s := outcome.state
  s!"{outcome.code}:{s.bufferLength},{s.pos},{s.cell.size},{s.cell.width},{s.closer}:{calls.length}:{String.intercalate ";" calls}"

def main : IO Unit := runTuple fun row => do
  let bits :: prior :: size :: width :: pos :: closer :: strip :: mode :: failAt :: bytes := row
    | throw (IO.userError "expected flush state and bytes")
  let buffer := bytes.map Int.toNat
  let lines := [if prior = 0 then [] else [FormatCell.mk ⟨1, 1⟩ true]]
  let output := LineConfig.mk false false false 32 4 []
  let config := FormatConfig.mk output 2 1 false
  let state := ResetState.mk buffer.length buffer.length pos.toNat ⟨size, width, false⟩ closer.toNat 1 (some 0) 0 0
  let writeMode := if mode = 2 then 3 else mode.toNat
  let noDefers := flushNoDefers bits.toNat config (strip != 0) buffer lines state writeMode failAt.toNat
  let internal := flush bits.toNat config (strip != 0) buffer lines state writeMode failAt.toNat
  let exported := publicFlush bits.toNat config (strip != 0) buffer lines state writeMode failAt.toNat
  return s!"{render noDefers}|{render internal}|{render exported}"
