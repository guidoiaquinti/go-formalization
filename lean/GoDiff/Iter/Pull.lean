import GoDiff.Math.Bits.Tuple
import GoLean.Iter.Pull

open GoLean.Iter

private def transcript (render : Option α → String)
    (state : PullState α) (script : List Int) : List String :=
  (pullTranscript state (script.map (· != 0))).map fun (next, answer) =>
    s!"{render answer}:{next.started}:{next.resumed}:{next.finished}"

def main : IO Unit := runTuple fun row => do
  let size :: data := row | throw (IO.userError "expected sequence length and script")
  let values := data.take size.toNat
  let script := data.drop size.toNat
  let single := transcript (fun value => value.elim "0,false" (s!"{·},true")) (pull values) script
  let pairs := transcript (fun value => value.elim "0,0,false" (fun (k,v) => s!"{k},{v},true"))
    (pull2 (values.map fun n => (n, -n-1))) script
  return String.intercalate " " (single ++ ["|"] ++ pairs)
