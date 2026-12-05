import GoDiff.Math.Bits.Tuple
import GoLean.Container.List.Initialization

open GoLean.Container.LinkedList

private def renderHeader : Option ListHeader → String
  | none => "panic"
  | some h => s!"{h.next} {h.prev} {h.length} {h.owner} {h.payload}"

def main : IO Unit := runTuple fun row => do
  match row with
  | [0, present, next, prev, length, owner, payload] =>
    let fields := if present == 0 then none else
      some (ListHeader.mk next.toNat prev.toNat length owner.toNat payload.toNat)
    return renderHeader (listInit 1 fields) ++ "|" ++ renderHeader (listLazyInit 1 fields)
  | [1, present, prev, owner] =>
    let fields := if present == 0 then none else
      some (NextFields.mk prev.toNat (if owner == 0 then none else some owner.toNat))
    return (elementPrev fields).elim "panic" toString
  | [2] => return renderHeader (listNew 1)
  | _ => throw (IO.userError "expected list initialization, predecessor, or construction input")
