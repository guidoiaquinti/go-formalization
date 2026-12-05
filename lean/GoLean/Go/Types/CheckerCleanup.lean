namespace GoLean.Go.Types.CheckerCleanup

structure CleanupResult where
  calls : List Nat
  pending : Option (List Nat)

/-- Go 1.27.0, go/types/check.go:524–530. Finite cleaners append work to
the tail. Fuel permits modeling a bounded observation of the loop. -/
def cleanup (spawn : Nat → List Nat) : Nat → List Nat → CleanupResult
  | _, [] => ⟨[], none⟩
  | 0, current :: rest => ⟨[], some (current :: rest)⟩
  | fuel + 1, current :: rest =>
    let run := cleanup spawn fuel (rest ++ spawn current)
    ⟨current :: run.calls, run.pending⟩

theorem emptyQueue (spawn : Nat → List Nat) (fuel : Nat) :
    cleanup spawn fuel [] = ⟨[], none⟩ := by cases fuel <;> rfl

/-- All previously queued entries precede the work they append. -/
theorem orderedPrefix (spawn : Nat → List Nat) (front back : List Nat) (fuel : Nat) :
    cleanup spawn (front.length + fuel) (front ++ back) =
      let tail := cleanup spawn fuel (back ++ front.flatMap spawn)
      ⟨front ++ tail.calls, tail.pending⟩ := by
  induction front generalizing back with
  | nil => simp
  | cons current rest ih =>
    simp only [List.length_cons, Nat.succ_add, List.cons_append, cleanup, List.flatMap_cons]
    rw [List.append_assoc, ← List.append_assoc back, ih]

/-- If the budget bounds the work weight of the queue, the final checker
has a nil cleaner slice. Each callback consumes at least one unit of weight. -/
theorem clearsQueue (spawn : Nat → List Nat) (weight : Nat → Nat)
    (decreases : ∀ id, 1 + ((spawn id).map weight).sum ≤ weight id)
    (fuel : Nat) (pending : List Nat) (enough : (pending.map weight).sum ≤ fuel) :
    (cleanup spawn fuel pending).pending = none := by
  induction fuel generalizing pending with
  | zero =>
    cases pending with
    | nil => rfl
    | cons current rest =>
      have step := decreases current
      simp only [List.map_cons, List.sum_cons] at enough
      omega
  | succ fuel ih =>
    cases pending with
    | nil => rfl
    | cons current rest =>
      change (cleanup spawn fuel (rest ++ spawn current)).pending = none
      apply ih
      have step := decreases current
      simp only [List.map_cons, List.sum_cons] at enough
      simp only [List.map_append, List.sum_append]
      omega

end GoLean.Go.Types.CheckerCleanup
