import GoLean.Internal.Trace.Version

namespace GoLean.Internal.Trace.Version

-- Go 1.27.0 internal/trace/tracev2/events.go, specs table, projected to nonempty names.
private def names : List (Nat × String) := [
  (1, "EventBatch"), (2, "Stacks"), (3, "Stack"),
  (4, "Strings"), (5, "String"), (6, "CPUSamples"),
  (7, "CPUSample"), (8, "Frequency"), (9, "ProcsChange"),
  (10, "ProcStart"), (11, "ProcStop"), (12, "ProcSteal"),
  (13, "ProcStatus"), (14, "GoCreate"), (15, "GoCreateSyscall"),
  (16, "GoStart"), (17, "GoDestroy"), (18, "GoDestroySyscall"),
  (19, "GoStop"), (20, "GoBlock"), (21, "GoUnblock"),
  (22, "GoSyscallBegin"), (23, "GoSyscallEnd"), (24, "GoSyscallEndBlocked"),
  (25, "GoStatus"), (26, "STWBegin"), (27, "STWEnd"),
  (28, "GCActive"), (29, "GCBegin"), (30, "GCEnd"),
  (31, "GCSweepActive"), (32, "GCSweepBegin"), (33, "GCSweepEnd"),
  (34, "GCMarkAssistActive"), (35, "GCMarkAssistBegin"), (36, "GCMarkAssistEnd"),
  (37, "HeapAlloc"), (38, "HeapGoal"), (39, "GoLabel"),
  (40, "UserTaskBegin"), (41, "UserTaskEnd"), (42, "UserRegionBegin"),
  (43, "UserRegionEnd"), (44, "UserLog"), (45, "GoSwitch"),
  (46, "GoSwitchDestroy"), (47, "GoCreateBlocked"), (48, "GoStatusStack"),
  (49, "ExperimentalBatch"), (50, "Sync"), (51, "ClockSnapshot"),
  (52, "EndOfGeneration"), (128, "Span"), (129, "SpanAlloc"),
  (130, "SpanFree"), (131, "HeapObject"), (132, "HeapObjectAlloc"),
  (133, "HeapObjectFree"), (134, "GoroutineStack"), (135, "GoroutineStackAlloc"),
  (136, "GoroutineStackFree")
]

private def specLength (version : Nat) : Nat :=
  match version with
  | 22 => 45
  | 23 => 50
  | 25 => 52
  | 26 => 137
  | _ => 0

/-- Go 1.27.0 internal/trace/version/version.go:48–59. -/
def eventName (version : BitVec 32) (event : BitVec 8) : String :=
  if !valid version then "<invalid trace version>"
  else if specLength version.toNat = 0 then "<v1 trace event type>"
  else
    let fallback := s!"Invalid({event.toNat})"
    if event.toNat < specLength version.toNat then
      ((names.find? fun entry => entry.1 == event.toNat).map Prod.snd).getD fallback
    else fallback

theorem eventName_invalid (version : BitVec 32) (event : BitVec 8)
    (invalid : valid version = false) :
    eventName version event = "<invalid trace version>" := by
  simp [eventName, invalid]

theorem eventName_legacy (event : BitVec 8) :
    eventName 11 event = "<v1 trace event type>" ∧
    eventName 19 event = "<v1 trace event type>" ∧
    eventName 21 event = "<v1 trace event type>" := by
  simp [eventName, valid, specLength]

end GoLean.Internal.Trace.Version
