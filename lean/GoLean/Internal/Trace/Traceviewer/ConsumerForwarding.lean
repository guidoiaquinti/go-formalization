namespace GoLean.Internal.Trace.Traceviewer

structure EmitterInit where
  consumer : Nat
  rangeStart : Int
  rangeEnd : Int
  frameChildren : List Nat
  resources : List Nat
  tasks : List Nat

/-- Go 1.27.0, src/internal/trace/traceviewer/emitter.go:290–301.
The callback accepts the unit and returns whether it panics. -/
def newEmitter (consumer : Nat) (start stop : Int) (consumeTimeUnit : String → Bool) :
    Option EmitterInit :=
  if consumeTimeUnit "ns" then none else some ⟨consumer, start, stop, [], [], []⟩

/-- Go 1.27.0, src/internal/trace/traceviewer/emitter.go:511–513. -/
def event (token : Option Nat) (consume : Option Nat → Bool → Bool) : Bool :=
  consume token true

/-- Go 1.27.0, src/internal/trace/traceviewer/emitter.go:619–621. -/
def optionalEvent (token : Option Nat) (consume : Option Nat → Bool → Bool) : Bool :=
  consume token false

/-- Go 1.27.0, src/internal/trace/traceviewer/emitter.go:520–522. -/
def focus (_stored id : UInt64) : UInt64 := id

theorem newEmitter_spec (consumer : Nat) (start stop : Int) (callback : String → Bool) :
    newEmitter consumer start stop callback =
      (if callback "ns" then none else some ⟨consumer, start, stop, [], [], []⟩) := rfl

theorem event_required (token : Option Nat) (consume : Option Nat → Bool → Bool) :
    event token consume = consume token true := rfl

theorem optionalEvent_optional (token : Option Nat) (consume : Option Nat → Bool → Bool) :
    optionalEvent token consume = consume token false := rfl

theorem focus_replaces (stored id : UInt64) : focus stored id = id := rfl

end GoLean.Internal.Trace.Traceviewer
