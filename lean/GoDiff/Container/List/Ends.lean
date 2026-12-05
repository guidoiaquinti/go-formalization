import GoDiff.Math.Bits.Tuple
import GoLean.Container.List.Ends

open GoLean.Container.LinkedList

def main : IO Unit := runTuple fun row => do
  let [present, length, next, prev] := row |
    throw (IO.userError "expected receiver, signed length, and two pointer tokens")
  let fields := if present == 0 then none else
    some (EndFields.mk length next.toNat prev.toNat)
  let render (value : Option Nat) := value.elim "panic" toString
  return render (listFront fields) ++ " " ++ render (listBack fields)
