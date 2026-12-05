namespace GoLean.Internal.Trace.TraceV2

structure EventSpec where
  name : String := ""
  args : Option (List String) := none
  stringIDs : Option (List Nat) := none
  stackIDs : Option (List Nat) := none
  startEvent : Nat := 0
  isTimedEvent : Bool := false
  hasData : Bool := false
  isStack : Bool := false
  experiment : Nat := 0

/-- Populated entries of the Go 1.27.0 table in internal/trace/tracev2/events.go. -/
private def populated : Nat → EventSpec
  | 1 => { name := "EventBatch", args := some ["gen", "m", "time", "size"] }
  | 2 => { name := "Stacks" }
  | 3 => { name := "Stack", args := some ["id", "nframes"], isStack := true }
  | 4 => { name := "Strings" }
  | 5 => { name := "String", args := some ["id"], hasData := true }
  | 6 => { name := "CPUSamples" }
  | 7 => { name := "CPUSample", args := some ["time", "m", "p", "g", "stack"], stackIDs := some [4] }
  | 8 => { name := "Frequency", args := some ["freq"] }
  | 9 => { name := "ProcsChange", args := some ["dt", "procs_value", "stack"], isTimedEvent := true, stackIDs := some [2] }
  | 10 => { name := "ProcStart", args := some ["dt", "p", "p_seq"], isTimedEvent := true }
  | 11 => { name := "ProcStop", args := some ["dt"], isTimedEvent := true }
  | 12 => { name := "ProcSteal", args := some ["dt", "p", "p_seq", "m"], isTimedEvent := true }
  | 13 => { name := "ProcStatus", args := some ["dt", "p", "pstatus"], isTimedEvent := true }
  | 14 => { name := "GoCreate", args := some ["dt", "new_g", "new_stack", "stack"], isTimedEvent := true, stackIDs := some [3, 2] }
  | 15 => { name := "GoCreateSyscall", args := some ["dt", "new_g"], isTimedEvent := true }
  | 16 => { name := "GoStart", args := some ["dt", "g", "g_seq"], isTimedEvent := true }
  | 17 => { name := "GoDestroy", args := some ["dt"], isTimedEvent := true }
  | 18 => { name := "GoDestroySyscall", args := some ["dt"], isTimedEvent := true }
  | 19 => { name := "GoStop", args := some ["dt", "reason_string", "stack"], isTimedEvent := true, stackIDs := some [2], stringIDs := some [1] }
  | 20 => { name := "GoBlock", args := some ["dt", "reason_string", "stack"], isTimedEvent := true, stackIDs := some [2], stringIDs := some [1] }
  | 21 => { name := "GoUnblock", args := some ["dt", "g", "g_seq", "stack"], isTimedEvent := true, stackIDs := some [3] }
  | 22 => { name := "GoSyscallBegin", args := some ["dt", "p_seq", "stack"], isTimedEvent := true, stackIDs := some [2] }
  | 23 => { name := "GoSyscallEnd", args := some ["dt"], startEvent := 22, isTimedEvent := true }
  | 24 => { name := "GoSyscallEndBlocked", args := some ["dt"], startEvent := 22, isTimedEvent := true }
  | 25 => { name := "GoStatus", args := some ["dt", "g", "m", "gstatus"], isTimedEvent := true }
  | 26 => { name := "STWBegin", args := some ["dt", "kind_string", "stack"], isTimedEvent := true, stackIDs := some [2], stringIDs := some [1] }
  | 27 => { name := "STWEnd", args := some ["dt"], startEvent := 26, isTimedEvent := true }
  | 28 => { name := "GCActive", args := some ["dt", "gc_seq"], isTimedEvent := true, startEvent := 29 }
  | 29 => { name := "GCBegin", args := some ["dt", "gc_seq", "stack"], isTimedEvent := true, stackIDs := some [2] }
  | 30 => { name := "GCEnd", args := some ["dt", "gc_seq"], startEvent := 29, isTimedEvent := true }
  | 31 => { name := "GCSweepActive", args := some ["dt", "p"], startEvent := 32, isTimedEvent := true }
  | 32 => { name := "GCSweepBegin", args := some ["dt", "stack"], isTimedEvent := true, stackIDs := some [1] }
  | 33 => { name := "GCSweepEnd", args := some ["dt", "swept_value", "reclaimed_value"], startEvent := 32, isTimedEvent := true }
  | 34 => { name := "GCMarkAssistActive", args := some ["dt", "g"], startEvent := 35, isTimedEvent := true }
  | 35 => { name := "GCMarkAssistBegin", args := some ["dt", "stack"], isTimedEvent := true, stackIDs := some [1] }
  | 36 => { name := "GCMarkAssistEnd", args := some ["dt"], startEvent := 35, isTimedEvent := true }
  | 37 => { name := "HeapAlloc", args := some ["dt", "heapalloc_value"], isTimedEvent := true }
  | 38 => { name := "HeapGoal", args := some ["dt", "heapgoal_value"], isTimedEvent := true }
  | 39 => { name := "GoLabel", args := some ["dt", "label_string"], isTimedEvent := true, stringIDs := some [1] }
  | 40 => { name := "UserTaskBegin", args := some ["dt", "task", "parent_task", "name_string", "stack"], isTimedEvent := true, stackIDs := some [4], stringIDs := some [3] }
  | 41 => { name := "UserTaskEnd", args := some ["dt", "task", "stack"], isTimedEvent := true, stackIDs := some [2] }
  | 42 => { name := "UserRegionBegin", args := some ["dt", "task", "name_string", "stack"], isTimedEvent := true, stackIDs := some [3], stringIDs := some [2] }
  | 43 => { name := "UserRegionEnd", args := some ["dt", "task", "name_string", "stack"], startEvent := 42, isTimedEvent := true, stackIDs := some [3], stringIDs := some [2] }
  | 44 => { name := "UserLog", args := some ["dt", "task", "key_string", "value_string", "stack"], isTimedEvent := true, stackIDs := some [4], stringIDs := some [2, 3] }
  | 45 => { name := "GoSwitch", args := some ["dt", "g", "g_seq"], isTimedEvent := true }
  | 46 => { name := "GoSwitchDestroy", args := some ["dt", "g", "g_seq"], isTimedEvent := true }
  | 47 => { name := "GoCreateBlocked", args := some ["dt", "new_g", "new_stack", "stack"], isTimedEvent := true, stackIDs := some [3, 2] }
  | 48 => { name := "GoStatusStack", args := some ["dt", "g", "m", "gstatus", "stack"], isTimedEvent := true, stackIDs := some [4] }
  | 49 => { name := "ExperimentalBatch", args := some ["exp", "gen", "m", "time"], hasData := true }
  | 50 => { name := "Sync" }
  | 51 => { name := "ClockSnapshot", args := some ["dt", "mono", "sec", "nsec"], isTimedEvent := true }
  | 52 => { name := "EndOfGeneration" }
  | 128 => { name := "Span", args := some ["dt", "id", "npages_value", "kindclass"], isTimedEvent := true, experiment := 1 }
  | 129 => { name := "SpanAlloc", args := some ["dt", "id", "npages_value", "kindclass"], isTimedEvent := true, experiment := 1 }
  | 130 => { name := "SpanFree", args := some ["dt", "id"], isTimedEvent := true, experiment := 1 }
  | 131 => { name := "HeapObject", args := some ["dt", "id", "type"], isTimedEvent := true, experiment := 1 }
  | 132 => { name := "HeapObjectAlloc", args := some ["dt", "id", "type"], isTimedEvent := true, experiment := 1 }
  | 133 => { name := "HeapObjectFree", args := some ["dt", "id"], isTimedEvent := true, experiment := 1 }
  | 134 => { name := "GoroutineStack", args := some ["dt", "id", "order"], isTimedEvent := true, experiment := 1 }
  | 135 => { name := "GoroutineStackAlloc", args := some ["dt", "id", "order"], isTimedEvent := true, experiment := 1 }
  | 136 => { name := "GoroutineStackFree", args := some ["dt", "id"], isTimedEvent := true, experiment := 1 }
  | _ => {}

/-- The complete initial Specs slice, including zero-valued reserved slots. -/
def traceV2Specs : List EventSpec := (List.range 137).map populated

theorem traceV2Specs_length : traceV2Specs.length = 137 := by
  simp [traceV2Specs]

theorem traceV2Specs_reserved_zero : traceV2Specs[127]? = some ({ name := "" } : EventSpec) := rfl

end GoLean.Internal.Trace.TraceV2
