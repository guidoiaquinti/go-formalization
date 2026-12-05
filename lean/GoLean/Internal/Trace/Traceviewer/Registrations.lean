namespace GoLean.Internal.Trace.Traceviewer

structure TaskEntry where
  name : List Nat
  sortIndex : Int

structure EmitterRegistration where
  resourceType : List Nat
  filter : Option (UInt64 → Option Bool)
  resources : Option (UInt64 → Option (List Nat))
  tasks : Option (UInt64 → Option TaskEntry)

/-- Go 1.27.0, src/internal/trace/traceviewer/emitter.go:341–347. -/
def setResourceType (state : EmitterRegistration) (name : List Nat) : EmitterRegistration :=
  { state with resourceType := name }

def setResourceFilter (state : EmitterRegistration) (filter : Option (UInt64 → Option Bool)) :
    EmitterRegistration :=
  { state with filter }

/-- Go 1.27.0, src/internal/trace/traceviewer/emitter.go:334–339.
A filter's none result represents a callback panic. Code 2 is a nil-map panic.
The Boolean records whether the callback ran. -/
def registerResource (state : EmitterRegistration) (id : UInt64) (name : List Nat) :
    Nat × Bool × EmitterRegistration :=
  let add := fun called =>
    match state.resources with
    | none => (2, called, state)
    | some entries =>
      (0, called, { state with resources := some (fun key => if key = id then some name else entries key) })
  match state.filter with
  | none => add false
  | some filter =>
    match filter id with
    | none => (1, true, state)
    | some false => (0, true, state)
    | some true => add true

/-- Go 1.27.0, src/internal/trace/traceviewer/emitter.go:349–351. -/
def registerTask (state : EmitterRegistration) (id : UInt64) (name : List Nat) (sortIndex : Int) :
    Nat × EmitterRegistration :=
  match state.tasks with
  | none => (2, state)
  | some entries =>
    (0, { state with tasks := some (fun key => if key = id then some ⟨name, sortIndex⟩ else entries key) })

theorem setResourceType_replaces (state : EmitterRegistration) (name : List Nat) :
    (setResourceType state name).resourceType = name := rfl

theorem setResourceFilter_replaces (state : EmitterRegistration) (filter : Option (UInt64 → Option Bool)) :
    (setResourceFilter state filter).filter = filter := rfl

theorem registerResource_rejected (state : EmitterRegistration) (filter : UInt64 → Option Bool)
    (id : UInt64) (name : List Nat) (installed : state.filter = some filter)
    (rejected : filter id = some false) :
    registerResource state id name = (0, true, state) := by
  simp [registerResource, installed, rejected]

theorem registerTask_stored (state : EmitterRegistration) (id : UInt64) (name : List Nat)
    (sortIndex : Int) (entries : UInt64 → Option TaskEntry) (initialized : state.tasks = some entries) :
    ((registerTask state id name sortIndex).2.tasks.bind (fun tasks => tasks id)) =
      some ⟨name, sortIndex⟩ := by
  simp [registerTask, initialized]

end GoLean.Internal.Trace.Traceviewer
