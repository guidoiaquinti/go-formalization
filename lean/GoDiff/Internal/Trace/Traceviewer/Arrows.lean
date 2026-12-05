import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Trace.Traceviewer.Arrows

open GoLean.Internal.Trace.Traceviewer

private def render (result : UInt64 × List ArrowEvent) : String :=
  let (seq, events) := result
  let rows := events.map fun e =>
    let name := String.intercalate "," (e.name.map toString)
    s!"{name}:{e.phase}:{e.time.toBits}:{e.thread}:{e.sectionID}:{e.id}:{e.stack}"
  s!"{seq}/{String.intercalate ";" rows}"

def main : IO Unit := runTuple fun row => do
  let lo :: hi :: start :: stop :: sequence :: sectionID :: source :: target :: stack :: rule :: bytes := row
    | throw (IO.userError "expected arrow input")
  let sequence ← wordInput 64 sequence
  let sectionID ← wordInput 64 sectionID
  let source ← wordInput 64 source
  let target ← wordInput 64 target
  let input := ArrowInput.mk (bytes.map Int.toNat) start stop source.toNat.toUInt64 stack target.toNat.toUInt64
  let filter := if rule = 0 then none else some (fun (id : UInt64) => rule = 1 || (rule = 2 && id == input.source))
  let (called, result) := arrow lo hi sequence.toNat.toUInt64 input filter
  let calls := String.intercalate "," (called.map toString)
  let task := taskArrow lo hi sequence.toNat.toUInt64 input
  let internal := emitArrow lo hi sequence.toNat.toUInt64 sectionID.toNat.toUInt64 input
  return s!"{(viewerTime start).toBits}|{(viewerTime stop).toBits}|{calls}|{render result}|{render task}|{render internal}"
