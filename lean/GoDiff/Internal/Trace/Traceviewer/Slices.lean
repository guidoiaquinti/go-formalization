import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Trace.Traceviewer.Slices

open GoLean.Internal.Trace.Traceviewer

private def renderBytes (bytes : List Nat) : String := String.intercalate "," (bytes.map toString)

private def render (e : SliceOutput) : String :=
  s!"{renderBytes e.name}:{e.phase}:{e.time.toBits}:{e.duration.toBits}:{e.pid}:{e.tid}:{e.id}:{e.stack}:{e.endStack}:{e.arg}:{renderBytes e.category}:{renderBytes e.scope}:{e.color}"

def main : IO Unit := runTuple fun row => do
  let lo :: hi :: start :: duration :: resource :: stack :: ending :: arg :: seq :: color :: rule :: name := row
    | throw (IO.userError "expected slice profile")
  let resource ← wordInput 64 resource
  let seq ← wordInput 64 seq
  let color ← wordInput 64 color
  let s := SliceInput.mk (name.map Int.toNat) start duration resource.toNat.toUInt64 stack ending arg.toNat
  let filter := if rule = 0 then none else some (fun (id : UInt64) => rule = 1 && id == s.resource)
  let internal := emitSlice lo hi 7 "explicit" s
  let (called, regular) := slice lo hi filter s
  let task := taskSlice lo hi s
  let (asyncCalled, id, asyncEvents) := asyncSlice lo hi seq.toNat.toUInt64 color.toNat.toUInt64 filter [99] [115] s
  let (instantCalled, point) := instant lo hi filter [99] s
  let one := fun (ev : Option SliceOutput) => (ev.map render).getD "-"
  return s!"{pickTaskColor s.resource}|{one internal}|{called}:{one regular}|{one task}|{asyncCalled}:{id}:{String.intercalate ";" (asyncEvents.map render)}|{instantCalled}:{one point}"
