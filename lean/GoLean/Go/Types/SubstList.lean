namespace GoLean.Go.Types.SubstList

inductive Decision where
  | keep
  | replace (identity : Nat)
  | panic

def callbacks : List Nat → List Decision → List Nat × Except Unit (List Nat)
  | [], _ => ([], .ok [])
  | input :: rest, script =>
    match script with
    | .panic :: _ => ([input], .error ())
    | _ =>
      let (trace, result) := callbacks rest script.tail
      let value := match script.head? with
        | some (.replace identity) => identity
        | _ => input
      (input :: trace, result.map (value :: ·))

/-- Go 1.27.0, go/types/subst.go:395–407. Under callbacks that do
not mutate the input storage, allocating on first change is observable
as a separate output exactly when a returned element differs. -/
def substList (storage : Nat) (input : List Nat) (script : List Decision) :
    List Nat × Except Unit (Option (Nat × List Nat)) :=
  let (trace, result) := callbacks input script
  (trace, result.map fun values => if values = input then none else some (storage + 1, values))

theorem substList_unchanged (storage : Nat) (input trace : List Nat) (script : List Decision)
    (observed : callbacks input script = (trace, .ok input)) :
    substList storage input script = (trace, .ok none) := by
  simp [substList, observed, Except.map]

theorem substList_changed (storage : Nat) (input trace values : List Nat)
    (script : List Decision) (observed : callbacks input script = (trace, .ok values))
    (different : values ≠ input) :
    substList storage input script = (trace, .ok (some (storage + 1, values))) := by
  simp [substList, observed, Except.map, different]

theorem substList_panicked (storage : Nat) (input trace : List Nat) (script : List Decision)
    (observed : callbacks input script = (trace, .error ())) :
    substList storage input script = (trace, .error ()) := by
  simp [substList, observed, Except.map]

theorem callbacks_keep (input : List Nat) : callbacks input [] = (input, .ok input) := by
  induction input with
  | nil => rfl
  | cons head tail ih => simp [callbacks, ih, Except.map]

theorem callbacks_first_panic (input : Nat) (remaining : List Nat) (remainingScript : List Decision) :
    callbacks (input :: remaining) (.panic :: remainingScript) = ([input], .error ()) := rfl

/-- A script determines the visited prefix and the replacement at each
visited position independently of the slice allocation. -/
inductive CallbackTrace : List Nat → List Decision → List Nat → Except Unit (List Nat) → Prop
  | empty (script) : CallbackTrace [] script [] (.ok [])
  | default (input) : CallbackTrace input [] input (.ok input)
  | stop (head rest script) : CallbackTrace (head :: rest) (.panic :: script) [head] (.error ())
  | keep (head) {input script trace result}
      (tail : CallbackTrace input script trace result) :
      CallbackTrace (head :: input) (.keep :: script) (head :: trace) (result.map (head :: ·))
  | change (head replacement) {input script trace result}
      (tail : CallbackTrace input script trace result) :
      CallbackTrace (head :: input) (.replace replacement :: script) (head :: trace)
        (result.map (replacement :: ·))

private theorem callbacks_trace (input : List Nat) (script : List Decision)
    (trace : List Nat) (result : Except Unit (List Nat))
    (expected : CallbackTrace input script trace result) :
    callbacks input script = (trace, result) := by
  induction expected with
  | empty => rfl
  | default => exact callbacks_keep _
  | stop => rfl
  | keep head tail ih => simp [callbacks, ih]
  | change head replacement tail ih => simp [callbacks, ih]

theorem substList_script (storage : Nat) (input : List Nat) (script : List Decision)
    (trace : List Nat) (result : Except Unit (List Nat))
    (expected : CallbackTrace input script trace result) :
    substList storage input script =
      (trace, match result with
        | .error () => .error ()
        | .ok values => if input = values then .ok none else .ok (some (storage + 1, values))) := by
  rw [substList, callbacks_trace input script trace result expected]
  cases result with
  | error fault => cases fault; rfl
  | ok values =>
    by_cases same : input = values
    · simp [same, Except.map]
    · simp [same, Ne.symm same, Except.map]

end GoLean.Go.Types.SubstList
