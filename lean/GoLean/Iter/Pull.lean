namespace GoLean.Iter

inductive Phase where
  | fresh
  | suspended
  | done
  deriving DecidableEq

structure PullState (α : Type) where
  remaining : List α
  phase : Phase
  started : Bool := false
  resumed : Nat := 0
  finished : Bool := false

/-- Observable state at the boundary between serial calls to next and stop.
A suspended producer resumes with true for next and false for stop. -/
def pullStep (state : PullState α) (stop : Bool) : PullState α × Option α :=
  match state.phase with
  | .done => (state, none)
  | phase =>
    if stop then
      ({ state with phase := .done, finished := phase == .suspended }, none)
    else
      let resumed := state.resumed + (if phase == .suspended then 1 else 0)
      match state.remaining with
      | [] => (⟨[], .done, true, resumed, true⟩, none)
      | value :: rest => (⟨rest, .suspended, true, resumed, false⟩, some value)

def pull (values : List Int) : PullState Int := ⟨values, .fresh, false, 0, false⟩

def pull2 (values : List (Int × Int)) : PullState (Int × Int) :=
  ⟨values, .fresh, false, 0, false⟩

theorem pull_first (value : Int) (rest : List Int) :
    pullStep (pull (value :: rest)) false =
      (⟨rest, .suspended, true, 0, false⟩, some value) := rfl

theorem pull2_first (key value : Int) (rest : List (Int × Int)) :
    pullStep (pull2 ((key, value) :: rest)) false =
      (⟨rest, .suspended, true, 0, false⟩, some (key, value)) := rfl

theorem pull_stop_fresh (values : List Int) :
    pullStep (pull values) true = (⟨values, .done, false, 0, false⟩, none) := rfl

theorem pull2_stop_fresh (values : List (Int × Int)) :
    pullStep (pull2 values) true = (⟨values, .done, false, 0, false⟩, none) := rfl

/-- The state after a prefix of calls. Count only the next calls before
    the first stop. Calls beyond exhaustion cannot add further resumes. -/
def pullBoundary (values : List α) (nexts : Nat) (stopped : Bool) : PullState α :=
  let phase :=
    if stopped || decide (values.length < nexts) then .done
    else if nexts = 0 then .fresh else .suspended
  ⟨values.drop nexts, phase, nexts != 0, min (nexts - 1) values.length,
    decide (values.length < nexts) || (stopped && nexts != 0)⟩

private theorem next_exhausted (values : List α) (nexts : Nat)
    (exhausted : values.length < nexts) :
    pullBoundary values nexts false = pullBoundary values (nexts + 1) false := by
  have rest : values.length ≤ nexts := by omega
  have rest' : values.length ≤ nexts + 1 := by omega
  have resumes : values.length ≤ nexts - 1 := by omega
  have exhausted' : values.length < nexts + 1 := by omega
  have nonzero : nexts ≠ 0 := by omega
  simp [pullBoundary, exhausted, exhausted', nonzero, List.drop_eq_nil_of_le,
    rest, rest', Nat.min_eq_right resumes]

private theorem pullBoundary_step (values : List α) (nexts : Nat) (stopped stop : Bool) :
    pullStep (pullBoundary values nexts stopped) stop =
      (pullBoundary values (if stopped || stop then nexts else nexts + 1) (stopped || stop),
       if stopped || stop then none else values[nexts]?) := by
  cases stopped
  · by_cases exhausted : values.length < nexts
    · have missing : values[nexts]? = none := List.getElem?_eq_none (by omega)
      cases stop
      · simp only [Bool.false_or, Bool.false_eq_true, ite_false, missing]
        rw [← next_exhausted values nexts exhausted]
        simp [pullBoundary, pullStep, exhausted]
      · simp [pullBoundary, pullStep, exhausted]
    · have available : nexts ≤ values.length := by omega
      cases stop
      · cases nexts with
        | zero =>
          cases values <;> simp [pullBoundary, pullStep]
        | succ k =>
          have resume : min k values.length = k := by
            exact Nat.min_eq_left (by omega)
          have resume' : min (k + 1) values.length = k + 1 :=
            Nat.min_eq_left available
          cases h : values.drop (k + 1) with
          | nil =>
            have size : values.length = k + 1 := by
              have length := congrArg List.length h
              simp at length
              omega
            have finish : values.length < k + 1 + 1 := by omega
            have rest : values.drop (k + 1 + 1) = [] :=
              List.drop_eq_nil_of_le (by omega)
            have missing : values[k + 1]? = none := List.getElem?_eq_none (by omega)
            simp [pullBoundary, pullStep, exhausted, resume, resume', h, finish, rest, missing]
          | cons value tail =>
            have length := congrArg List.length h
            simp at length
            have finish : ¬values.length < k + 1 + 1 := by omega
            have rest : values.drop (k + 1 + 1) = tail := by
              rw [← List.drop_drop, h]
              rfl
            have found : values[k + 1]? = some value := by
              have head := congrArg List.head? h
              simpa [List.head?_drop] using head
            simp [pullBoundary, pullStep, exhausted, resume, resume', h, finish, rest, found]
      · cases nexts <;> simp [pullBoundary, pullStep, exhausted]
  · simp [pullBoundary, pullStep]

/-- Observable state and optional answer after each serial operation. None
    represents the typed zero result with a false validity indicator. -/
def pullTranscript : PullState α → List Bool → List (PullState α × Option α)
  | _, [] => []
  | state, op :: rest =>
    let step := pullStep state op
    step :: pullTranscript step.1 rest

/-- Cursor reference that indexes the original values and counts the next
    calls preceding stop, independent of the coroutine state transition. -/
def cursorTranscript (values : List α) :
    Nat → Bool → List Bool → List (PullState α × Option α)
  | _, _, [] => []
  | nexts, stopped, stop :: rest =>
    let closed := stopped || stop
    let count := if closed then nexts else nexts + 1
    let answer := if closed then none else values[nexts]?
    (pullBoundary values count closed, answer) :: cursorTranscript values count closed rest

private theorem transcript_eq (values : List α) (script : List Bool)
    (nexts : Nat) (stopped : Bool) :
    pullTranscript (pullBoundary values nexts stopped) script =
      cursorTranscript values nexts stopped script := by
  induction script generalizing nexts stopped with
  | nil => rfl
  | cons stop rest ih =>
    simp only [pullTranscript, cursorTranscript, pullBoundary_step, ih]

theorem pull_transcript (values : List Int) (script : List Bool) :
    pullTranscript (pull values) script = cursorTranscript values 0 false script := by
  exact transcript_eq values script 0 false

theorem pull2_transcript (values : List (Int × Int)) (script : List Bool) :
    pullTranscript (pull2 values) script = cursorTranscript values 0 false script := by
  exact transcript_eq values script 0 false

end GoLean.Iter
