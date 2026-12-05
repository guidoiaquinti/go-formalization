import GoDiff.Math.Bits.Tuple
import GoLean.Iter.Coro

open GoLean.Iter.Coro

private def actor : Thread → String
  | .caller => "C"
  | .worker => "W"

private def execute : Coro → List Int → List String
  | state, [] =>
    let active := (coroswitch state).getD state
    [actor active.running ++ ":return", actor coroReturn.running ++ ":done"]
  | state, value :: rest =>
    let active := (coroswitch state).getD state
    let suspended := (coroswitch active).getD active
    [s!"{actor active.running}:{value}", actor suspended.running ++ ":yield"] ++
      execute suspended rest

def main : IO Unit := runTuple fun row => do
  let _length :: values := row | throw (IO.userError "expected length and values")
  return String.intercalate " " ([(actor newcoro.running) ++ ":new"] ++ execute newcoro values)
