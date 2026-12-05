import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Trace.Traceviewer.Metadata

open GoLean.Internal.Trace.Traceviewer

private def render (events : List MetadataEvent) : String :=
  String.intercalate ";" (events.map fun e =>
    let value := match e.value with
      | .name name => "n:" ++ String.intercalate "," (name.map toString)
      | .priority priority => s!"s:{priority}"
    s!"{e.label}:{e.pid}:{e.tid}:{value}")

def main : IO Unit := runTuple fun row => do
  let width :: pid :: tid :: priority :: focus :: task :: resource :: failAt :: failFlush :: name := row
    | throw (IO.userError "expected metadata profile")
  let pid ← wordInput 64 pid
  let tid ← wordInput 64 tid
  let focus ← wordInput 64 focus
  let name := name.map Int.toNat
  let tid := tid.toNat.toUInt64
  let procs := processMeta pid.toNat.toUInt64 name priority
  let threads := threadMeta pid.toNat.toUInt64 tid name priority
  let tasks := if task = 0 then [] else [(tid, 84 :: name, priority)]
  let resources := if resource = 0 then [] else [(tid, 82 :: name)]
  let (emitted, flushed, failed) := deliverMetadata failAt.toNat (failFlush != 0)
    (emitterFlush width.toNat name focus.toNat.toUInt64 tasks resources)
  return s!"{render procs}|{render threads}|{flushed}:{failed}:{render emitted}"
