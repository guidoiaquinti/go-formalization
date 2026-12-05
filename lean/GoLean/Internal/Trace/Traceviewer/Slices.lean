import GoLean.Internal.Trace.Traceviewer.Arrows

namespace GoLean.Internal.Trace.Traceviewer

private def taskColors : Array String :=
  #["thread_state_uninterruptible", "thread_state_iowait", "thread_state_running",
    "thread_state_runnable", "thread_state_unknown", "light_memory_dump",
    "background_memory_dump", "detailed_memory_dump", "good", "bad", "terrible",
    "olive", "rail_response", "rail_animation", "rail_idle", "rail_load",
    "heap_dump_child_node_arrow", "cq_build_running", "cq_build_passed",
    "cq_build_failed", "cq_build_abandoned", "cq_build_attempt_runnig", "cq_build_attempt_passed"]

/-- Go 1.27.0, src/internal/trace/traceviewer/emitter.go:784–813. -/
def pickTaskColor (id : UInt64) : String := taskColors[id.toNat % taskColors.size]!

structure SliceInput where
  name : List Nat
  ts : Int
  duration : Int
  resource : UInt64
  stack : Int
  endStack : Int
  arg : Nat

structure SliceOutput where
  name : List Nat
  phase : String
  time : Float
  duration : Float := 0
  pid : UInt64 := 0
  tid : UInt64
  id : UInt64 := 0
  stack : Int := 0
  endStack : Int := 0
  arg : Nat := 0
  category : List Nat := []
  scope : List Nat := []
  color : String := ""

private def endTime (s : SliceInput) : Int :=
  (BitVec.ofInt 64 (s.ts + s.duration)).toInt

private def inRange (lo hi : Int) (s : SliceInput) : Bool :=
  tsWithinRange lo hi s.ts || tsWithinRange lo hi (endTime s)

/-- Go 1.27.0, src/internal/trace/traceviewer/emitter.go:364–380. -/
def emitSlice (lo hi : Int) (sectionID : UInt64) (color : String) (s : SliceInput) :
    Option SliceOutput :=
  if inRange lo hi s then
    some {
      name := s.name
      phase := "X"
      time := viewerTime s.ts
      duration := viewerTime s.duration
      pid := sectionID
      tid := s.resource
      stack := s.stack
      endStack := s.endStack
      arg := s.arg
      color }
  else none

/-- Go 1.27.0, src/internal/trace/traceviewer/emitter.go:353–358. -/
def slice (lo hi : Int) (filter : Option (UInt64 → Bool)) (s : SliceInput) :
    Bool × Option SliceOutput :=
  let accepted := (filter.map (· s.resource)).getD true
  (filter.isSome, if accepted then emitSlice lo hi 0 "" s else none)

/-- Go 1.27.0, src/internal/trace/traceviewer/emitter.go:360–362. -/
def taskSlice (lo hi : Int) (s : SliceInput) : Option SliceOutput :=
  emitSlice lo hi 2 (pickTaskColor s.resource) s

/-- Go 1.27.0, src/internal/trace/traceviewer/emitter.go:392–425. -/
def asyncSlice (lo hi : Int) (seq colorIndex : UInt64) (filter : Option (UInt64 → Bool))
    (category scope : List Nat) (s : SliceInput) : Bool × UInt64 × List SliceOutput :=
  if !inRange lo hi s then (false, seq, [])
  else if !(filter.map (· s.resource)).getD true then (filter.isSome, seq, [])
  else
    let color := if colorIndex = 0 then "" else pickTaskColor colorIndex
    let id := seq + 1
    let begin : SliceOutput := {
      name := s.name
      phase := "b"
      time := viewerTime s.ts
      tid := s.resource
      id
      stack := s.stack
      category
      scope
      color }
    let ending := { begin with phase := "e", time := viewerTime (endTime s), stack := s.endStack, arg := s.arg }
    (filter.isSome, id, [begin, ending])

/-- Go 1.27.0, src/internal/trace/traceviewer/emitter.go:436–456. -/
def instant (lo hi : Int) (filter : Option (UInt64 → Bool)) (category : List Nat) (s : SliceInput) :
    Bool × Option SliceOutput :=
  if !tsWithinRange lo hi s.ts then (false, none)
  else if !(filter.map (· s.resource)).getD true then (filter.isSome, none)
  else
    (filter.isSome, some {
      name := s.name
      phase := "I"
      time := viewerTime s.ts
      tid := s.resource
      stack := s.stack
      arg := s.arg
      category
      scope := [116] })

theorem pickTaskColor_spec (id : UInt64) :
    pickTaskColor id = taskColors[id.toNat % 23]! := rfl

theorem emitSlice_outside (lo hi : Int) (sectionID : UInt64) (color : String) (s : SliceInput)
    (outside : inRange lo hi s = false) : emitSlice lo hi sectionID color s = none := by
  simp [emitSlice, outside]

theorem slice_denied (lo hi : Int) (filter : UInt64 → Bool) (s : SliceInput)
    (denied : filter s.resource = false) : slice lo hi (some filter) s = (true, none) := by
  simp [slice, denied]

theorem taskSlice_section (lo hi : Int) (s : SliceInput) :
    taskSlice lo hi s = emitSlice lo hi 2 (pickTaskColor s.resource) s := rfl

theorem asyncSlice_outside (lo hi : Int) (seq colorIndex : UInt64) (filter : Option (UInt64 → Bool))
    (category scope : List Nat) (s : SliceInput) (outside : inRange lo hi s = false) :
    asyncSlice lo hi seq colorIndex filter category scope s = (false, seq, []) := by
  simp [asyncSlice, outside]

theorem instant_outside (lo hi : Int) (filter : Option (UInt64 → Bool))
    (category : List Nat) (s : SliceInput) (outside : tsWithinRange lo hi s.ts = false) :
    instant lo hi filter category s = (false, none) := by
  simp [instant, outside]

end GoLean.Internal.Trace.Traceviewer
