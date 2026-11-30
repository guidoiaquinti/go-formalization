import GoDiff.Math.Bits.Tuple
import GoLean.Html.Template.JoinRange

open GoLean.Html.Template
open GoLean.Html.Template.ContextMetadata

def main : IO Unit := runTuple fun row => do
  let [initial, b, c] := row | throw (IO.userError "expected starting state and two jumps")
  let ctx (state : Int) : Context := {state := BitVec.ofInt 8 state}
  let jump (state : Int) (line : Nat) := if state < 0 then [] else [(ctx state, line)]
  let merge (a b : Context) : Except String Context :=
    match join a b with
    | .error _ => .error "branch"
    | .ok result => if result.state == 27 then .error "prior" else .ok result
  match joinRange merge (ctx initial) (jump b 17) (jump c 23) with
  | .ok result => return toString result.state.toNat
  | .error (line, description) => return s!"{line} {description}"
