namespace GoLean.IO

structure PipeState where
  closed : Bool
  readError : Option Nat
  writeError : Option Nat

/-- Go 1.27.0 io/pipe.go:195–202. The first two results denote the
same underlying pipe in the reader and writer. The two data channels
and the shutdown channel are unbuffered. -/
def pipe (identity : Nat) : Nat × Nat × Nat × Nat × Nat × PipeState :=
  (identity, identity, 0, 0, 0, ⟨false, none, none⟩)

theorem pipe_paired (identity : Nat) :
    (pipe identity).1 = (pipe identity).2.1 := rfl

theorem pipe_open (identity : Nat) :
    (pipe identity).2.2.2.2.2.closed = false := rfl

theorem pipe_initialFields (identity : Nat) :
    (pipe identity).2.2.1 = 0 ∧ (pipe identity).2.2.2.1 = 0 ∧
    (pipe identity).2.2.2.2.1 = 0 ∧
    (pipe identity).2.2.2.2.2.readError = none ∧
    (pipe identity).2.2.2.2.2.writeError = none :=
  ⟨rfl, rfl, rfl, rfl, rfl⟩

theorem pipe_distinct (first second : Nat) (distinct : first ≠ second) :
    (pipe first).1 ≠ (pipe second).1 := distinct

/-- Go 1.27.0 io/pipe.go:21–28. Under the lock, remembers the first
non-nil error interface. -/
def onceErrorStore (current next : Option α) : Option α :=
  match current with
  | none => next
  | some _ => current

theorem onceErrorStore_empty (next : Option α) :
    onceErrorStore none next = next := rfl

theorem onceErrorStore_occupied (first : α) (next : Option α) :
    onceErrorStore (some first) next = some first := rfl

/-- Go 1.27.0 io/pipe.go:29–33. Reads the current slot under the mutex. -/
def onceErrorLoad (current : Option α) : Option α := current

theorem onceErrorLoad_value (current : Option α) :
    onceErrorLoad current = current := rfl

/-- Go 1.27.0 io/pipe.go:108–115. Tag 1 denotes ErrClosedPipe. -/
def pipeReadCloseError (state : PipeState) : Nat :=
  if state.readError.isNone then state.writeError.getD 1 else 1

theorem pipeReadCloseError_peer (failure : Nat) (closed : Bool) :
    pipeReadCloseError ⟨closed, none, some failure⟩ = failure := rfl

theorem pipeReadCloseError_self (failure : Nat) (peer : Option Nat) (closed : Bool) :
    pipeReadCloseError ⟨closed, some failure, peer⟩ = 1 := rfl

theorem pipeReadCloseError_empty (closed : Bool) :
    pipeReadCloseError ⟨closed, none, none⟩ = 1 := rfl

/-- Go 1.27.0 io/pipe.go:117–124. Tag 1 denotes ErrClosedPipe. -/
def pipeWriteCloseError (state : PipeState) : Nat :=
  if state.writeError.isNone then state.readError.getD 1 else 1

theorem pipeWriteCloseError_peer (failure : Nat) (closed : Bool) :
    pipeWriteCloseError ⟨closed, some failure, none⟩ = failure := rfl

theorem pipeWriteCloseError_self (failure : Nat) (peer : Option Nat) (closed : Bool) :
    pipeWriteCloseError ⟨closed, peer, some failure⟩ = 1 := rfl

theorem pipeWriteCloseError_empty (closed : Bool) :
    pipeWriteCloseError ⟨closed, none, none⟩ = 1 := rfl

/-- Go 1.27.0 io/pipe.go:67–75. Stores the applicable default if
the supplied error is nil and closes the shared state. -/
def pipeCloseRead (state : PipeState) (failure : Option Nat) : Option Unit × PipeState :=
  (none, { state with closed := true, readError := some (state.readError.getD (failure.getD 1)) })

theorem pipeCloseRead_transition (state : PipeState) (failure : Option Nat) :
    pipeCloseRead state failure =
      (none, { state with closed := true, readError := some (state.readError.getD (failure.getD 1)) }) := rfl

theorem pipeCloseRead_twice (state : PipeState) (first next : Option Nat) :
    pipeCloseRead (pipeCloseRead state first).2 next = pipeCloseRead state first := rfl

def pipeReaderCloseWithError (state : PipeState) (failure : Option Nat) : Option Unit × PipeState :=
  pipeCloseRead state failure

theorem pipeReaderCloseWithError_first (state : PipeState) (failure : Option Nat) :
    (pipeReaderCloseWithError state failure).2.readError =
      some (state.readError.getD (failure.getD 1)) := rfl

theorem pipeReaderCloseWithError_twice (state : PipeState) (first next : Option Nat) :
    pipeReaderCloseWithError (pipeReaderCloseWithError state first).2 next =
      pipeReaderCloseWithError state first := rfl

/-- Go 1.27.0 io/pipe.go:139–141. Close supplies a nil error. -/
def pipeReaderClose (state : PipeState) : Option Unit × PipeState :=
  pipeReaderCloseWithError state none

theorem pipeReaderClose_preserves (state : PipeState) :
    pipeReaderClose state =
      (none, { state with closed := true, readError := some (state.readError.getD 1) }) := rfl

theorem pipeReaderClose_twice (state : PipeState) :
    pipeReaderClose (pipeReaderClose state).2 = pipeReaderClose state := rfl

/-- Go 1.27.0 io/pipe.go:98–106. Stores the applicable default if
the supplied error is nil and closes the shared state. -/
def pipeCloseWrite (state : PipeState) (failure : Option Nat) : Option Unit × PipeState :=
  (none, { state with closed := true, writeError := some (state.writeError.getD (failure.getD 5)) })

theorem pipeCloseWrite_transition (state : PipeState) (failure : Option Nat) :
    pipeCloseWrite state failure =
      (none, { state with closed := true, writeError := some (state.writeError.getD (failure.getD 5)) }) := rfl

theorem pipeCloseWrite_twice (state : PipeState) (first next : Option Nat) :
    pipeCloseWrite (pipeCloseWrite state first).2 next = pipeCloseWrite state first := rfl

def pipeWriterCloseWithError (state : PipeState) (failure : Option Nat) : Option Unit × PipeState :=
  pipeCloseWrite state failure

theorem pipeWriterCloseWithError_first (state : PipeState) (failure : Option Nat) :
    pipeWriterCloseWithError state failure =
      (none, { state with closed := true, writeError := some (state.writeError.getD (failure.getD 5)) }) := rfl

theorem pipeWriterCloseWithError_twice (state : PipeState) (first second : Option Nat) :
    pipeWriterCloseWithError (pipeWriterCloseWithError state first).2 second =
      pipeWriterCloseWithError state first := rfl

/-- Go 1.27.0 io/pipe.go:166–168. Close passes nil to CloseWithError. -/
def pipeWriterClose (state : PipeState) : Option Unit × PipeState :=
  pipeWriterCloseWithError state none

theorem pipeWriterClose_recordsEOF (state : PipeState) :
    pipeWriterClose state =
      (none, { state with closed := true, writeError := some (state.writeError.getD 5) }) := rfl

/-- Go 1.27.0 io/pipe.go:50–66, 108–115, 133–135. The input
represents an offered slice when the pipe is open. Tag 1 is ErrClosedPipe. -/
def pipeRead (state : PipeState) (capacity offered : Nat) : Nat × Option Nat :=
  if state.closed then
    (0, some (if state.readError.isSome then 1 else state.writeError.getD 1))
  else (min capacity offered, none)

def pipeReaderRead (state : PipeState) (capacity offered : Nat) : Nat × Option Nat :=
  pipeRead state capacity offered

theorem pipeRead_handshake (state : PipeState) (capacity offered : Nat)
    (openPipe : state.closed = false) :
    pipeRead state capacity offered = (min capacity offered, none) := by
  simp [pipeRead, openPipe]

theorem pipeRead_closed (state : PipeState) (capacity offered : Nat)
    (closed : state.closed = true) :
    pipeRead state capacity offered = (0, some (pipeReadCloseError state)) := by
  cases state with
  | mk isClosed reader writer =>
    cases reader <;> simp_all [pipeRead, pipeReadCloseError]

theorem pipeReaderRead_open (state : PipeState) (capacity offered : Nat)
    (openPipe : state.closed = false) :
    pipeReaderRead state capacity offered = (min capacity offered, none) := by
  simp [pipeReaderRead, pipeRead, openPipe]

theorem pipeReaderRead_closed (readError writeError : Option Nat) (capacity offered : Nat) :
    pipeReaderRead ⟨true, readError, writeError⟩ capacity offered =
      (0, some (if readError.isSome then 1 else writeError.getD 1)) := rfl

/-- Go 1.27.0 io/pipe.go:77–94, 160–162. Each entry supplies the
capacity of an available reader. Exhaustion means the pipe closes
with the supplied error before any more acknowledgments. -/
def pipeWrite (remaining : Nat) (capacities : List Nat) (closeError : Nat) :
    Nat × Option Nat :=
  match capacities with
  | [] => (0, some closeError)
  | cap :: rest =>
    let consumed := min cap remaining
    if consumed = remaining then (consumed, none)
    else
      let (later, err) := pipeWrite (remaining - consumed) rest closeError
      (consumed + later, err)

def pipeWriterWrite (remaining : Nat) (capacities : List Nat) (closeError : Nat) :
    Nat × Option Nat :=
  pipeWrite remaining capacities closeError

theorem pipeWrite_single (remaining capacity closeError : Nat)
    (short : capacity < remaining) :
    pipeWrite remaining [capacity] closeError = (capacity, some closeError) := by
  simp [pipeWrite, Nat.min_eq_left (Nat.le_of_lt short), Nat.ne_of_lt short]

theorem pipeWrite_closed (remaining closeError : Nat) :
    pipeWrite remaining [] closeError = (0, some closeError) := rfl

theorem pipeWrite_total (remaining : Nat) (capacities : List Nat) (closeError : Nat) :
    pipeWrite remaining capacities closeError =
      if remaining ≤ capacities.sum ∧ capacities ≠ [] then (remaining, none)
      else (capacities.sum, some closeError) := by
  induction capacities generalizing remaining with
  | nil => simp [pipeWrite]
  | cons cap rest ih =>
    by_cases fits : remaining ≤ cap
    · have h : remaining ≤ cap + rest.sum := by omega
      simp [pipeWrite, Nat.min_eq_right fits, h]
    · have lt : cap < remaining := by omega
      have neq : cap ≠ remaining := by omega
      rw [pipeWrite, Nat.min_eq_left (Nat.le_of_lt lt), ite_eq_right neq, ih]
      by_cases empty : rest = []
      · subst rest
        simp [fits]
      · have cover : remaining - cap ≤ rest.sum ↔ remaining ≤ cap + rest.sum := by omega
        by_cases complete : remaining ≤ cap + rest.sum
        · have consumed : cap + (remaining - cap) = remaining := by omega
          simp [List.sum_cons, empty, cover, complete, consumed]
        · simp [List.sum_cons, empty, cover, complete]

theorem pipeWriterWrite_finishes (remaining capacity closeError : Nat) (rest : List Nat)
    (fits : remaining ≤ capacity) :
    pipeWriterWrite remaining (capacity :: rest) closeError = (remaining, none) := by
  simp [pipeWriterWrite, pipeWrite, Nat.min_eq_right fits]

theorem pipeWriterWrite_partial (remaining capacity closeError : Nat) (short : capacity < remaining) :
    pipeWriterWrite remaining [capacity] closeError = (capacity, some closeError) := by
  simp [pipeWriterWrite, pipeWrite, Nat.min_eq_left (Nat.le_of_lt short), Nat.ne_of_lt short]

end GoLean.IO
