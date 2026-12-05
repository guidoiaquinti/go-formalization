import GoLean.Internal.Trace.Traceviewer.EmitterState

namespace GoLean.Internal.Trace.Traceviewer

/-- Go 1.27.0, src/internal/trace/traceviewer/emitter.go:715–717. -/
def viewerTime (nanos : Int) : Float := Float.ofInt nanos / (1000 : Float)

structure ArrowInput where
  name : List Nat
  start : Int
  stop : Int
  source : UInt64
  stack : Int
  target : UInt64

structure ArrowEvent where
  name : List Nat
  phase : Nat
  time : Float
  thread : UInt64
  sectionID : UInt64
  id : UInt64
  stack : Int

/-- Go 1.27.0, src/internal/trace/traceviewer/emitter.go:478–499. -/
def emitArrow (lo hi : Int) (sequence sectionID : UInt64) (input : ArrowInput) :
    UInt64 × List ArrowEvent :=
  if tsWithinRange lo hi input.start && tsWithinRange lo hi input.stop then
    let next := sequence + 1
    (next, [⟨input.name, 115, viewerTime input.start, input.source, sectionID, next, input.stack⟩,
      ⟨input.name, 116, viewerTime input.stop, input.target, sectionID, next, 0⟩])
  else (sequence, [])

/-- Go 1.27.0, src/internal/trace/traceviewer/emitter.go:467–472.
The callback transcript records the resources passed to the optional filter. -/
def arrow (lo hi : Int) (sequence : UInt64) (input : ArrowInput)
    (filter : Option (UInt64 → Bool)) : List UInt64 × (UInt64 × List ArrowEvent) :=
  match filter with
  | none => ([], emitArrow lo hi sequence 0 input)
  | some accept =>
    if !accept input.source then ([input.source], (sequence, []))
    else if !accept input.target then ([input.source, input.target], (sequence, []))
    else ([input.source, input.target], emitArrow lo hi sequence 0 input)

/-- Go 1.27.0, src/internal/trace/traceviewer/emitter.go:474–476. -/
def taskArrow (lo hi : Int) (sequence : UInt64) (input : ArrowInput) :
    UInt64 × List ArrowEvent :=
  emitArrow lo hi sequence 2 input

theorem viewerTime_units (nanos : Int) : viewerTime nanos = Float.ofInt nanos / 1000 := rfl

theorem emitArrow_outside (lo hi : Int) (sequence sectionID : UInt64) (input : ArrowInput)
    (outside : tsWithinRange lo hi input.start = false) :
    emitArrow lo hi sequence sectionID input = (sequence, []) := by
  simp [emitArrow, outside]

theorem arrow_shortCircuit (lo hi : Int) (sequence : UInt64) (input : ArrowInput)
    (accept : UInt64 → Bool) (denied : accept input.source = false) :
    arrow lo hi sequence input (some accept) = ([input.source], (sequence, [])) := by
  simp [arrow, denied]

theorem taskArrow_section (lo hi : Int) (sequence : UInt64) (input : ArrowInput) :
    taskArrow lo hi sequence input = emitArrow lo hi sequence 2 input := rfl

end GoLean.Internal.Trace.Traceviewer
