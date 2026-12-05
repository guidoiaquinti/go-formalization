namespace GoLean.Errors

/-- Slot zero represents an unallocated generic scratch cell, token one a typed
nil, and larger tokens the projected identity of the stored error. -/
structure AsResult where
  code : Nat
  value : Nat
  slot : Nat
  calls : List Nat

inductive AsTree where
  | node (token : Nat) (present : Bool) (assignable : Nat) (custom : Nat)
      (unwrapKind : Nat) (children : List AsTree)

def AsTree.present : AsTree → Bool
  | .node _ present _ _ _ _ => present

/-- The work queue preserves the source's tail loop and depth-first child
recursion. The nongeneric entry assigns its caller's slot on a direct match;
the generic entry returns that value without touching its scratch slot.
Custom false and panic outcomes retain any preceding mutation to the slot.
Go 1.27.0, src/errors/wrap.go:121–149,176–204. -/
def asSearch (generic : Bool) : Nat → Nat → List AsTree → AsResult
  | 0, slot, _ => ⟨0, 0, slot, []⟩
  | _, slot, [] => ⟨0, 0, slot, []⟩
  | fuel + 1, slot, .node token present assignable custom kind children :: rest =>
    if !present then
      if generic then asSearch generic fuel slot rest else ⟨2, 0, slot, []⟩
    else if assignable != 0 then
      if generic then ⟨1, assignable, slot, []⟩ else ⟨1, 0, assignable, []⟩
    else
      let calls := if custom == 0 then [] else [2 * token]
      let slot := if custom != 0 && slot == 0 then 1 else slot
      let slot := if custom == 2 || custom == 4 || custom == 5 then token + 1024 else slot
      if custom == 3 || custom == 4 then ⟨1, if generic then slot else 0, slot, calls⟩
      else if custom == 5 then ⟨2, 0, slot, calls⟩
      else
        let calls := calls ++ (if kind != 0 then [2 * token + 1] else [])
        if kind == 3 then ⟨2, 0, slot, calls⟩
        else
          let descendants := if kind == 1 || kind == 2 then children.filter AsTree.present else []
          let result := asSearch generic fuel slot (descendants ++ rest)
          { result with calls := calls ++ result.calls }

/-- Public As's nil fast path and target checks precede any delegation.
Go 1.27.0, src/errors/wrap.go:102–119. -/
def errorAs (targetShape fuel slot : Nat) (root : AsTree) : AsResult :=
  if !root.present then ⟨0, 0, slot, []⟩
  else if targetShape != 0 then ⟨targetShape + 2, 0, slot, []⟩
  else asSearch false fuel slot [root]

def errorAsSearch (fuel slot : Nat) (root : AsTree) : AsResult :=
  asSearch false fuel slot [root]

/-- Public AsType lazily initializes its scratch cell; Go 1.27.0,
src/errors/wrap.go:167–174. -/
def errorAsType (fuel : Nat) (root : AsTree) : AsResult :=
  if !root.present then ⟨0, 0, 0, []⟩ else asSearch true fuel 0 [root]

def errorAsTypeSearch (fuel slot : Nat) (root : AsTree) : AsResult :=
  asSearch true fuel slot [root]

theorem errorAs_nilBeforeValidation (token shape fuel slot : Nat) :
    errorAs shape fuel slot (.node token false 0 0 0 []) = ⟨0, 0, slot, []⟩ := rfl

theorem errorAs_invalidBeforeMatch (token shape fuel slot : Nat) :
    errorAs (shape + 1) (fuel + 1) slot (.node token true 1 4 0 []) =
      ⟨shape + 1 + 2, 0, slot, []⟩ := rfl

theorem errorAsSearch_directFirst (token fuel slot assignment custom kind : Nat)
    (children : List AsTree) :
    errorAsSearch (fuel + 1) slot (.node token true (assignment + 1) custom kind children) =
      ⟨1, 0, assignment + 1, []⟩ := rfl

theorem errorAsSearch_falseWritePersists (token fuel slot : Nat) :
    errorAsSearch (fuel + 1) slot (.node token true 0 2 0 []) =
      ⟨0, 0, token + 1024, [2 * token]⟩ := by cases fuel <;> rfl

theorem errorAsSearch_panicWritePersists (token fuel slot : Nat) :
    errorAsSearch (fuel + 1) slot (.node token true 0 5 0 []) =
      ⟨2, 0, token + 1024, [2 * token]⟩ := rfl

theorem errorAsType_nil (token fuel : Nat) :
    errorAsType fuel (.node token false 0 0 0 []) = ⟨0, 0, 0, []⟩ := rfl

theorem errorAsType_directLeavesCellUnallocated (token fuel assignment custom kind : Nat)
    (children : List AsTree) :
    errorAsType (fuel + 1) (.node token true (assignment + 1) custom kind children) =
      ⟨1, assignment + 1, 0, []⟩ := rfl

theorem errorAsTypeSearch_directPreservesCell (token fuel slot assignment custom kind : Nat)
    (children : List AsTree) :
    errorAsTypeSearch (fuel + 1) slot (.node token true (assignment + 1) custom kind children) =
      ⟨1, assignment + 1, slot, []⟩ := rfl

theorem errorAsTypeSearch_reusesCellDepthFirst (token child skipped fuel slot : Nat) :
    errorAsTypeSearch (fuel + 2) slot
      (.node token true 0 2 2 [
        .node skipped false 0 0 0 [],
        .node child true 0 3 0 [],
        .node skipped true 0 5 0 []
      ]) = ⟨1, token + 1024, token + 1024, [2 * token, 2 * token + 1, 2 * child]⟩ := rfl

private inductive AsStep where
  | stop (result : AsResult)
  | visit (slot : Nat) (children : List AsTree) (calls : List Nat)

private def asOutcome (generic : Bool) (slot : Nat) : AsTree → AsStep
  | .node token present assignable custom kind children =>
    if !present then
      if generic then .visit slot [] [] else .stop ⟨2, 0, slot, []⟩
    else if assignable ≠ 0 then
      .stop (if generic then ⟨1, assignable, slot, []⟩ else ⟨1, 0, assignable, []⟩)
    else
      let after :=
        if custom ∈ [2, 4, 5] then token + 1024
        else if custom ≠ 0 then max 1 slot else slot
      let delegate := if custom = 0 then [] else [2 * token]
      if custom ∈ [3, 4] then .stop ⟨1, if generic then after else 0, after, delegate⟩
      else if custom = 5 then .stop ⟨2, 0, after, delegate⟩
      else
        let calls := if kind = 0 then delegate else delegate ++ [2 * token + 1]
        if kind = 3 then .stop ⟨2, 0, after, calls⟩
        else .visit after (if kind ∈ [1, 2] then children.filter AsTree.present else []) calls

private def continueAs (generic : Bool) (fuel : Nat) (rest : List AsTree) : AsStep → AsResult
  | .stop result => result
  | .visit slot children calls =>
    let result := asSearch generic fuel slot (children ++ rest)
    { result with calls := calls ++ result.calls }

private theorem asSearch_step (generic : Bool) (fuel slot : Nat) (root : AsTree)
    (rest : List AsTree) :
    asSearch generic (fuel + 1) slot (root :: rest) =
      continueAs generic fuel rest (asOutcome generic slot root) := by
  rcases root with ⟨token, present, assignable, custom, kind, children⟩
  have allocated (value : Nat) : (if value = 0 then 1 else value) = max 1 value := by
    cases value <;> simp
  have outcomes : custom = 0 ∨ custom = 1 ∨ custom = 2 ∨ custom = 3 ∨
      custom = 4 ∨ custom = 5 ∨ 5 < custom := by omega
  by_cases noUnwrap : kind = 0 <;> by_cases unwrapPanic : kind = 3 <;>
    rcases outcomes with rfl | rfl | rfl | rfl | rfl | rfl | other <;>
    cases present <;> cases generic <;>
    simp [asSearch, asOutcome, continueAs,
      show ∀ c : Nat, 5 < c → c ≠ 0 by omega, show ∀ c : Nat, 5 < c → c ≠ 2 by omega,
      show ∀ c : Nat, 5 < c → c ≠ 3 by omega, show ∀ c : Nat, 5 < c → c ≠ 4 by omega,
      show ∀ c : Nat, 5 < c → c ≠ 5 by omega, *] <;> split <;> rfl

private theorem asSearch_failure_value (generic : Bool) (fuel slot : Nat) (nodes : List AsTree)
    (failed : (asSearch generic fuel slot nodes).code = 0) :
    (asSearch generic fuel slot nodes).value = 0 := by
  induction fuel generalizing slot nodes with
  | zero => rfl
  | succ fuel ih =>
    cases nodes with
    | nil => rfl
    | cons root rest =>
      rw [asSearch_step] at failed ⊢
      cases step : asOutcome generic slot root with
      | visit next children calls =>
        exact ih next (children ++ rest) (by simpa [step, continueAs] using failed)
      | stop result =>
        rw [step] at failed
        have nonzero : result.code ≠ 0 := by
          rcases root with ⟨token, present, assignable, custom, kind, children⟩
          cases present <;> cases generic <;> simp [asOutcome] at step <;>
            (try split at step) <;> (try simp_all) <;>
            (try split at step) <;> (try simp_all) <;>
            (try split at step) <;> (try simp_all) <;>
            (try split at step) <;> (try simp_all) <;> cases step <;> simp
        exact False.elim (nonzero failed)

theorem errorAsSearch_spec (fuel slot : Nat) (root : AsTree) :
    errorAsSearch (fuel + 1) slot root =
      continueAs false fuel [] (asOutcome false slot root) :=
  asSearch_step false fuel slot root []

theorem errorAsTypeSearch_spec (fuel slot : Nat) (root : AsTree) :
    errorAsTypeSearch (fuel + 1) slot root =
      continueAs true fuel [] (asOutcome true slot root) :=
  asSearch_step true fuel slot root []

/-- A nil error returns before target validation. Valid targets and nonnil
errors enter the same private search with the caller's slot. -/
theorem errorAs_spec (shape fuel slot : Nat) (root : AsTree) :
    errorAs shape fuel slot root =
      match root.present, shape with
      | false, _ => ⟨0, 0, slot, []⟩
      | true, 0 => errorAsSearch fuel slot root
      | true, shape + 1 => ⟨shape + 3, 0, slot, []⟩ := by
  cases present : root.present <;> cases shape <;> simp [errorAs, errorAsSearch, present]

/-- Every public generic search begins with an unallocated scratch slot.
The private outcome distinguishes a returned value from a write to that slot. -/
theorem errorAsType_spec (fuel : Nat) (root : AsTree) :
    errorAsType fuel root =
      match root.present with
      | false => ⟨0, 0, 0, []⟩
      | true => errorAsTypeSearch fuel 0 root := by
  cases present : root.present <;> simp [errorAsType, errorAsTypeSearch, present]

theorem errorAsType_failure_zero (fuel : Nat) (root : AsTree)
    (failed : (errorAsType fuel root).code = 0) :
    (errorAsType fuel root).value = 0 := by
  by_cases present : root.present
  · have entered : errorAsType fuel root = asSearch true fuel 0 [root] := by
      simp [errorAsType, present]
    rw [entered] at failed ⊢
    exact asSearch_failure_value true fuel 0 [root] failed
  · simp [errorAsType, present]

end GoLean.Errors
