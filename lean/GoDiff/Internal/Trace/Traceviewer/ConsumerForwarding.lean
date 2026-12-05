import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Trace.Traceviewer.ConsumerForwarding

open GoLean.Internal.Trace.Traceviewer

def main : IO Unit := runTuple fun row => do
  let [consumer, start, stop, stored, id, present, failInit, failEvent] := row
    | throw (IO.userError "expected consumer, interval, IDs and callback behavior")
  let stored ← wordInput 64 stored
  let id ← wordInput 64 id
  let token := if present = 0 then none else some id.toNat
  let constructed := newEmitter consumer.toNat start stop
    (fun unit => if unit = "ns" then failInit != 0 else failInit == 0)
  let render := match constructed with
    | none => "-"
    | some init => s!"{init.consumer}:{init.rangeStart}:{init.rangeEnd}:{init.frameChildren.length}:{init.resources.length}:{init.tasks.length}"
  let callback := fun (required : Bool) (actual : Option Nat) (flag : Bool) =>
    if actual = token ∧ flag = required then failEvent != 0 else failEvent == 0
  let required := event token (callback true)
  let optional := optionalEvent token (callback false)
  return s!"{render}|{focus stored.toNat.toUInt64 id.toNat.toUInt64}|{required}|{optional}"
