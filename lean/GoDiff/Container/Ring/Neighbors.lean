import GoDiff.Math.Bits.Tuple
import GoLean.Container.Ring.Neighbors

open GoLean.Container.Ring

private def identity (n : Int) : Option Nat :=
  if n == 0 then none else some n.toNat

def main : IO Unit := runTuple fun row => do
  let [direction, present, next, prev, payload] := row
    | throw (IO.userError "expected direction, presence, links and payload")
  let node := if present == 0 then none else some {
    next := identity next, prev := identity prev, payload := payload == 1
  }
  let outcome := if direction == 0 then ringNext 1 node else ringPrev 1 node
  match outcome with
  | .panic => return "panic"
  | .returned result after =>
    return s!"{result.getD 0} {after.next.getD 0} {after.prev.getD 0} {if after.payload then 1 else 0}"
