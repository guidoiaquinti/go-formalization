import GoDiff.Math.Bits.Tuple
import GoLean.Container.Ring.Construction

open GoLean.Container.Ring

private def identity (n : Int) : Option Nat :=
  if n == 0 then none else some n.toNat

def main : IO Unit := runTuple fun row => do
  match row with
  | [0, present, next, prev, payload] =>
    let node := if present == 0 then none else some {
      next := identity next, prev := identity prev, payload := payload == 1
    }
    match ringInit 1 node with
    | .panic => return "panic"
    | .returned result after =>
      return s!"{result.getD 0} {after.next.getD 0} {after.prev.getD 0} {if after.payload then 1 else 0}"
  | [1, n] =>
    match ringNew n with
    | none => return "nil"
    | some ring =>
      let valid := (List.range ring.size).all fun i =>
        let node := ring.node i
        node.next == some ((i + 1) % ring.size) &&
        node.prev == some ((i + ring.size - 1) % ring.size) && !node.payload
      return s!"{ring.size} {valid}"
  | [2, mode, size, position, shift] =>
    let input := if mode == 0 then MoveInput.absent else if mode == 1 then
      MoveInput.unlinked else MoveInput.linked size.toNat position.toNat
    match ringMove shift input with
    | .panic => return "panic"
    | .returned pos initialized => return s!"{pos} {initialized}"
  | _ => throw (IO.userError "invalid ring construction row")
