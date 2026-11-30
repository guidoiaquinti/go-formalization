import GoDiff.Math.Bits.Tuple
import GoLean.Html.Template.ComputeOutCtx

open GoLean.Html.Template

def main : IO Unit := runTuple fun row => do
  let [initial, first, acceptedFirst, second, acceptedSecond] := row
    | throw (IO.userError "expected initial context and two body results")
  let body (history : List Int) (assumed : Int) :=
    let (out, accepted) := if history.isEmpty then (first, acceptedFirst) else (second, acceptedSecond)
    (history ++ [assumed], out, accepted != 0)
  let (history, result) := computeOutCtx body (fun c => c == -1) (-2) [] initial
  return s!"{result}|{String.intercalate "," (history.map toString)}"
