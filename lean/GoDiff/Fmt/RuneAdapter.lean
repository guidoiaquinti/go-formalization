import GoDiff.Math.Bits.Tuple
import GoLean.Fmt.RuneAdapter

open GoLean.Fmt

private def snapshot (state : RuneAdapter) : String :=
  String.intercalate "," ([
    toString state.peek, toString state.input.length, toString state.pending.length] ++
    state.pending.map toString)

def main : IO Unit := runTuple fun row => do
  let ops :: ending :: bytes := row
    | throw (IO.userError "expected fmt rune adapter input")
  let mut state : RuneAdapter :=
    { input := bytes.map Int.toNat, terminalError := ending.toNat }
  let mut outputs := []
  for i in [0:8] do
    let op := ops.toNat / 3^i % 3
    let (result, next) :=
      if op == 0 then
        let (r, width, err, state) := adapterReadRune state
        (String.intercalate "," [toString r, toString width, toString err], state)
      else if op == 1 then
        let (ok, state) := adapterUnreadRune state
        (toString ok, state)
      else
        let (b, err, state) := adapterReadByte state
        (toString b ++ "," ++ toString err, state)
    state := next
    outputs := outputs ++ [result ++ "," ++ snapshot state]
  return String.intercalate "|" outputs
