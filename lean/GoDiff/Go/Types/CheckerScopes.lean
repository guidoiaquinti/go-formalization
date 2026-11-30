import GoLean.Go.Types.CheckerScopes
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Types.CheckerScopes
open GoLean.Go.Types.ScopeLookup (Object)

def main : IO Unit := runTuple fun row => do
  match row with
  | [0, parent, count, record, node] =>
    let n := if node == 0 then none else if node == 1 then some (3, 4) else some (5, 7)
    return match openScope parent.toNat count.toNat n (record != 0) "trace" with
    | none => "panic"
    | some o => s!"{o.parent}:{o.number}:{o.start}:{o.finish}:{o.childrenAfter}:{o.recorded}:{o.comment}"
  | [1, current] =>
    return (closeScope (if current < 0 then none else some current.toNat)).map toString |>.getD "panic"
  | [2, node, scope, record] =>
    return (recordScope (node != 0) (scope != 0) (record != 0) 1 2).map toString |>.getD "panic"
  | [3, child, parent, grand, position] =>
    let value := fun (id : Nat) (pos : Int) =>
      if pos < 0 then none else some (Object.mk id pos.toNat)
    let chain := [(1,value 1 child), (2,value 2 parent), (3,value 3 grand)]
    let summary := (lookupScope chain position.toNat).getD (0, 0)
    return s!"{summary.1}:{summary.2}:{(lookup chain position.toNat).getD 0}"
  | _ => throw (IO.userError "invalid checker scope row")
