import GoDiff.Math.Bits.Tuple
import GoLean.Html.Template.EscapeTemplateBody

open GoLean.Html.Template
open GoLean.Html.Template.ContextMetadata

def main : IO Unit := runTuple fun row => do
  let [assumed, candidate, js, recursive] := row
    | throw (IO.userError "expected assumed state, candidate state, JS context, recursion")
  let start : Context := {state := BitVec.ofInt 8 assumed}
  let candidate : Context := {state := BitVec.ofInt 8 candidate, jsCtx := BitVec.ofInt 8 js}
  let seed (_ : Nat × Bool) (c : Context) := (c.state.toNat, false)
  let traverse (s : Nat × Bool) (_ : Context) := ((s.1, recursive != 0), candidate, recursive != 0)
  let (state, result, accepted) := escapeTemplateBody seed traverse (fun _ s => s) (99, false) start
  return s!"{result.state.toNat} {result.jsCtx.toNat} {accepted} {state.1} {state.2}"
