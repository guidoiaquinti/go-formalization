import GoDiff.Math.Bits.Tuple
import GoLean.Internal.LazyRegexp.Lifecycle

open GoLean.Internal.LazyRegexp

private def wire (bytes : List Nat) : String :=
  ":" ++ String.intercalate "," (bytes.map toString)

private def showState (state : State) : String :=
  wire state.source ++ "/" ++ state.compiled.elim "-" wire

private def trace (valid : List Nat → Bool) : State → List Int → List String
  | _, [] => []
  | state, op :: rest =>
    let (next, failed) := if op = 0 then re valid state else build valid state
    s!"{failed}/{showState next}" :: trace valid next rest

def main : IO Unit := runTuple fun row => do
  let eager :: accepted :: size :: data := row
    | throw (IO.userError "expected eager flag, accepted flag, source and calls")
  let source := (data.take size.toNat).map Int.toNat
  let calls := data.drop size.toNat
  let valid := fun bytes : List Nat => bytes.isEmpty || accepted != 0
  match newRegexp valid (eager != 0) source with
  | none => return "panic"
  | some state => return String.intercalate " " (showState state :: trace valid state calls)
