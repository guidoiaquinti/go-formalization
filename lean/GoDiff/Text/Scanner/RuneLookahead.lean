import GoDiff.Math.Bits.Tuple
import GoLean.Text.Scanner.RuneLookahead

open GoLean.Text.Scanner

private def step (state : RuneLookahead) (op : Int) : String × RuneLookahead :=
  let (ch, nextState) :=
    if op == 0 then let after := peek state; (after.cached, after)
    else next state
  let errors := String.intercalate "" (nextState.errorLog.map toString)
  (s!"{ch}:{nextState.line}:{errors}", nextState)

def main : IO Unit := runTuple fun row => do
  let line :: count :: rest := row | throw (IO.userError "expected line and operation count")
  let state : RuneLookahead := ⟨-2, rest.drop count.toNat, 0, line, []⟩
  let (observations, _) := (rest.take count.toNat).foldl (fun (rows, state) op =>
    let (row, nextState) := step state op
    (rows.push row, nextState)) (#[], state)
  return String.intercalate "|" observations.toList
