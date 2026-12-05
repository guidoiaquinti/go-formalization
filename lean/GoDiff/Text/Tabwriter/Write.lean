import GoDiff.Math.Bits.Tuple
import GoLean.Text.Tabwriter.Write

open GoLean.Text.Tabwriter

private def render (bytes : List Nat) : String := String.intercalate "," (bytes.map toString)

def main : IO Unit := runTuple fun row => do
  let bits :: strip :: html :: debug :: mode :: failAt :: bytes := row
    | throw (IO.userError "expected flags, write response and input bytes")
  let output := LineConfig.mk false false (debug != 0) 32 4 []
  let config := WriteConfig.mk (strip != 0) (html != 0) ⟨output, 2, 1, false⟩
  let result := writerWrite bits.toNat config initialWriteState (bytes.map Int.toNat) mode.toNat failAt.toNat
  let s := result.state
  let calls := String.intercalate ";" (result.calls.map render)
  let lines := String.intercalate ";" (s.lines.map fun line =>
    String.intercalate "/" (line.map fun c => s!"{c.size},{c.width},{if c.hardTab then 1 else 0}"))
  return s!"{result.count}|{result.code}|{render s.buffer}|{s.pos},{s.current.size},{s.current.width},{s.closer}|{s.lines.length}:{lines}|{result.calls.length}:{calls}"
