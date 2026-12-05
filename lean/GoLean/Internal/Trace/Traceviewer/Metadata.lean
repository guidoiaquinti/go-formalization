namespace GoLean.Internal.Trace.Traceviewer

inductive MetadataValue where
  | name (value : List Nat)
  | priority (value : Int)

structure MetadataEvent where
  label : String
  pid : UInt64
  tid : UInt64
  value : MetadataValue

/-- Go 1.27.0, src/internal/trace/traceviewer/emitter.go:652–667.
These metadata events have phase M and are required. -/
def threadMeta (pid tid : UInt64) (name : List Nat) (priority : Int) : List MetadataEvent :=
  [⟨"thread_name", pid, tid, .name name⟩, ⟨"thread_sort_index", pid, tid, .priority priority⟩]

/-- Go 1.27.0, src/internal/trace/traceviewer/emitter.go:669–683. -/
def processMeta (pid : UInt64) (name : List Nat) (priority : Int) : List MetadataEvent :=
  [⟨"process_name", pid, 0, .name name⟩, ⟨"process_sort_index", pid, 0, .priority priority⟩]

private def bytes (s : String) : List Nat := s.toUTF8.data.toList.map UInt8.toNat

/-- Go 1.27.0, src/internal/trace/traceviewer/emitter.go:623–650.
Task and resource lists are provided in Go map iteration order. -/
def emitterFlush (bits : Nat) (resourceType : List Nat) (focus : UInt64)
    (tasks : List (UInt64 × List Nat × Int)) (resources : List (UInt64 × List Nat)) :
    List MetadataEvent :=
  processMeta 1 (bytes "STATS") 0 ++
    (if tasks.isEmpty then [] else processMeta 2 (bytes "TASKS") 1) ++
    tasks.flatMap (fun (id, name, rank) => threadMeta 2 id name rank) ++
    processMeta 0 resourceType 2 ++
    threadMeta 0 1000004 (bytes "GC") (-6) ++
    threadMeta 0 1000002 (bytes "Network") (-5) ++
    threadMeta 0 1000001 (bytes "Timers") (-4) ++
    threadMeta 0 1000003 (bytes "Syscalls") (-3) ++
    resources.flatMap (fun (id, name) =>
      threadMeta 0 id name (if focus != 0 && id == focus then -2 else (BitVec.ofNat bits id.toNat).toInt))

/-- The consumer flush callback follows the metadata events and is skipped
if one of those callbacks panics. -/
def deliverMetadata (failAt : Nat) (failFlush : Bool) (events : List MetadataEvent) :
    List MetadataEvent × Bool × Bool :=
  if failAt = 0 ∨ events.length < failAt then (events, true, failFlush)
  else (events.take failAt, false, true)

theorem threadMeta_pair (pid tid : UInt64) (name : List Nat) (priority : Int) :
    (threadMeta pid tid name priority).length = 2 := rfl

theorem processMeta_pair (pid : UInt64) (name : List Nat) (priority : Int) :
    (processMeta pid name priority).length = 2 := rfl

theorem emitterFlush_withoutCustom (bits : Nat) (resourceType : List Nat) (focus : UInt64) :
    (emitterFlush bits resourceType focus [] []).length = 12 := rfl

end GoLean.Internal.Trace.Traceviewer
