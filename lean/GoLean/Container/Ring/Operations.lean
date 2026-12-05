namespace GoLean.Container.Ring

structure Links where
  next : Nat
  prev : Nat
  deriving DecidableEq

/-- Node zero represents nil. A nonzero node with zero next is lazily initialized. -/
abbrev LinkState := Nat → Links

private def set (state : LinkState) (node : Nat) (links : Links) : LinkState :=
  fun i => if i = node then links else state i

private def ready (state : LinkState) (node : Nat) : LinkState :=
  if (state node).next = 0 then set state node ⟨node, node⟩ else state

private def setNext (state : LinkState) (i next : Nat) : LinkState :=
  set state i ⟨next, (state i).prev⟩

private def setPrev (state : LinkState) (i prev : Nat) : LinkState :=
  set state i ⟨(state i).next, prev⟩

/-- Go 1.27.0, src/container/ring/ring.go:90–102. Apply the pointer writes
in source order so that aliasing of either argument and either neighbor is retained. -/
def ringLink (state : LinkState) (r s : Nat) : Option (Nat × LinkState) :=
  if r = 0 then none else
    let afterNext := ready state r
    let n := (afterNext r).next
    if s = 0 then some (n, afterNext) else
      let afterPrev := ready afterNext s
      let p := (afterPrev s).prev
      let a := setNext afterPrev r s
      let b := setPrev a s r
      let c := setPrev b n p
      some (n, setNext c p n)

private def moveNode (state : LinkState) (backward : Bool) : Nat → Nat → Nat
  | 0, node => node
  | steps + 1, node =>
    moveNode state backward steps (if backward then (state node).prev else (state node).next)

/-- Go 1.27.0, src/container/ring/ring.go:107–112. For initialized rings the
fixture bounds the signed movement. A lazy ring initializes before any movement. -/
def ringUnlink (state : LinkState) (r : Nat) (count : Int) :
    Option (Nat × LinkState) :=
  if count ≤ 0 then some (0, state) else
    if r = 0 then none else
      if (state r).next = 0 then ringLink (ready state r) r r else
        let steps := count + 1
        ringLink state r (moveNode state (steps < 0) steps.natAbs r)

structure DoOutcome where
  calls : List Int
  panicked : Bool
  initialized : Bool
  deriving DecidableEq

private def callTail (initialized : Bool) : List Int → Nat → DoOutcome
  | [], _ => ⟨[], false, initialized⟩
  | value :: _, 0 => ⟨[value], true, initialized⟩
  | value :: tail, remaining + 1 =>
    let result := callTail initialized tail remaining
    { result with calls := value :: result.calls }

/-- Go 1.27.0, src/container/ring/ring.go:129–136. The first call precedes
the initial Next. A panic index stands for the callback panicking on that call. -/
def ringDo (rootedValues : List Int) (lazy : Bool) (panicIndex : Nat) : DoOutcome :=
  match rootedValues with
  | [] => ⟨[], false, false⟩
  | root :: tail =>
    match panicIndex with
    | 0 => ⟨[root], true, false⟩
    | remaining + 1 =>
      let result := callTail lazy tail remaining
      { result with calls := root :: result.calls }

theorem ringLink_nil_receiver (state : LinkState) (s : Nat) :
    ringLink state 0 s = none := rfl

theorem ringLink_nil_argument (state : LinkState) (r : Nat) (hr : r ≠ 0)
    (linked : (state r).next ≠ 0) :
    ringLink state r 0 = some ((state r).next, state) := by
  simp [ringLink, hr, ready, linked]


theorem ringLink_lazy_nil_argument (state : LinkState) (r : Nat) (hr : r ≠ 0)
    (lazy : (state r).next = 0) :
    ringLink state r 0 = some (r, fun i => if i = r then ⟨r, r⟩ else state i) := by
  simp [ringLink, hr, ready, lazy, set]
  rfl

/-- The two edge rewrites, including their priority on overlapping endpoints. -/
def reconnect (state : LinkState) (r s n p : Nat) : LinkState :=
  fun i => ⟨if i = p then n else if i = r then s else (state i).next,
            if i = n then p else if i = s then r else (state i).prev⟩

private theorem reconnect_order (state : LinkState) (r s n p : Nat) :
    setNext (setPrev (setPrev (setNext state r s) s r) n p) p n =
      reconnect state r s n p := by
  funext i
  by_cases hp : i = p <;> by_cases hr : i = r <;>
    by_cases hn : i = n <;> by_cases hs : i = s <;>
    simp_all [setNext, setPrev, set, reconnect]

theorem ringLink_reconnect (state : LinkState) (r s : Nat) (hr : r ≠ 0) (hs : s ≠ 0) :
    let source := ready state r
    let initialized := ready source s
    ringLink state r s = some ((source r).next,
      reconnect initialized r s (source r).next (initialized s).prev) := by
  simp [ringLink, hr, hs, reconnect_order]

/-- On initialized cycles, Link replaces the two boundary edges and their
    reverse links. All other links agree pointwise, even for singleton or
    adjacent endpoints. The same equation applies to a split or a splice. -/
theorem ringLink_cycle_edges (state : LinkState) (r s n p : Nat)
    (hr : r ≠ 0) (hs : s ≠ 0)
    (hnext : (state r).next = n) (hn : n ≠ 0)
    (hprev : (state s).prev = p) (hlinked : (state s).next ≠ 0) :
    ringLink state r s = some (n, reconnect state r s n p) := by
  simpa [ready, hnext, hn, hprev, hlinked] using ringLink_reconnect state r s hr hs

theorem ringLink_distinct (state : LinkState) (r s n p : Nat)
    (hr : r ≠ 0) (hs : s ≠ 0) (hn : n ≠ 0) (hnext : (state r).next = n)
    (hprev : (state s).prev = p) (hlinked : (state s).next ≠ 0)
    (hrs : r ≠ s) (hrn : r ≠ n) (hrp : r ≠ p)
    (hsn : s ≠ n) (hsp : s ≠ p) (hnp : n ≠ p) :
    ∃ after, ringLink state r s = some (n, after) ∧
      (after r).next = s ∧ (after s).prev = r ∧
      (after n).prev = p ∧ (after p).next = n := by
  simp [ringLink, hr, hs, hn, hnext, hprev, ready, hlinked]
  simp [setNext, setPrev, set, hrs, hrn, hrp, hsn, hsp, hnp, Ne.symm hrs,
    Ne.symm hrn, Ne.symm hrp, Ne.symm hsn, Ne.symm hsp, Ne.symm hnp]

theorem ringUnlink_nonpositive (state : LinkState) (r : Nat) (n : Int) (h : n ≤ 0) :
    ringUnlink state r n = some (0, state) := by
  simp [ringUnlink, h]

private theorem moveNode_index (state : LinkState) (node : Nat → Nat)
    (next : ∀ i, (state (node i)).next = node (i + 1)) (steps i : Nat) :
    moveNode state false steps (node i) = node (i + steps) := by
  induction steps generalizing i with
  | zero => rfl
  | succ steps ih =>
    simp only [moveNode, Bool.false_eq_true, ite_false, next, ih]
    congr 1
    omega

theorem ringUnlink_positive (state : LinkState) (node : Nat → Nat)
    (next : ∀ i, (state (node i)).next = node (i + 1)) (n : Nat) (positive : 0 < n)
    (present : node 0 ≠ 0) (linked : node 1 ≠ 0) :
    ringUnlink state (node 0) n = ringLink state (node 0) (node (n + 1)) := by
  have hlinked : (state (node 0)).next ≠ 0 := by simpa [next] using linked
  have hn : ¬ (n : Int) ≤ 0 := by omega
  have hcast : ((n : Int) + 1) = ((n + 1 : Nat) : Int) := by omega
  simp only [ringUnlink, hn, present, hlinked, ite_false, hcast]
  have hdir : decide (((n + 1 : Nat) : Int) < 0) = false := by simp; omega
  rw [hdir, Int.natAbs_natCast, moveNode_index state node next, Nat.zero_add]

theorem ringUnlink_nil_positive (state : LinkState) (n : Int) (positive : 0 < n) :
    ringUnlink state 0 n = none := by
  simp [ringUnlink, Int.not_le.mpr positive]

theorem ringUnlink_lazy_positive (state : LinkState) (r : Nat) (n : Int)
    (positive : 0 < n) (hr : r ≠ 0) (lazy : (state r).next = 0) :
    ringUnlink state r n = some (r, fun i => if i = r then ⟨r, r⟩ else state i) := by
  simp [ringUnlink, Int.not_le.mpr positive, hr, lazy, ringLink, ready, set,
    setNext, setPrev]
  funext i
  by_cases hi : i = r <;> simp [set, hi]

/-- The old successor is returned and every link is determined by the two
    cuts at the root and at the last removed node. Indexing the same cycle
    periodically expresses zero and nonzero remainders without disjointness
    assumptions on the boundary nodes. -/
theorem ringUnlink_cycle_edges (state : LinkState) (node : Nat → Nat)
    (next : ∀ i, (state (node i)).next = node (i + 1))
    (prev : ∀ i, (state (node (i + 1))).prev = node i)
    (present : ∀ i, node i ≠ 0) (n : Nat) (positive : 0 < n) :
    ringUnlink state (node 0) n = some (node 1,
      reconnect state (node 0) (node (n + 1)) (node 1) (node n)) := by
  rw [ringUnlink_positive state node next n positive (present 0) (present 1)]
  exact ringLink_cycle_edges state (node 0) (node (n + 1)) (node 1) (node n)
    (present 0) (present (n + 1)) (next 0) (present 1) (prev n)
    (by rw [next]; exact present _)

theorem ringUnlink_cycle_no_removal (state : LinkState) (node : Nat → Nat)
    (next : ∀ i, (state (node i)).next = node (i + 1))
    (prev : ∀ i, (state (node (i + 1))).prev = node i)
    (present : ∀ i, node i ≠ 0) (n : Nat) (positive : 0 < n)
    (whole_cycle : node n = node 0) (successor : node (n + 1) = node 1) :
    ringUnlink state (node 0) n = some (node 1, state) := by
  rw [ringUnlink_cycle_edges state node next prev present n positive, whole_cycle, successor]
  have hnext : (state (node 0)).next = node 1 := next 0
  have hprev : (state (node 1)).prev = node 0 := prev 0
  congr 2
  funext i
  have nextAt : i = node 0 → (state i).next = node 1 := fun h => by rw [h, hnext]
  have prevAt : i = node 1 → (state i).prev = node 0 := fun h => by rw [h, hprev]
  have nextEq : (if i = node 0 then node 1 else (state i).next) = (state i).next := by
    split
    · exact (nextAt (by assumption)).symm
    · rfl
  have prevEq : (if i = node 1 then node 0 else (state i).prev) = (state i).prev := by
    split
    · exact (prevAt (by assumption)).symm
    · rfl
  simp only [reconnect, nextEq, prevEq]

theorem ringUnlink_cycle_modulo (state : LinkState) (node : Nat → Nat)
    (next : ∀ i, (state (node i)).next = node (i + 1))
    (prev : ∀ i, (state (node (i + 1))).prev = node i)
    (present : ∀ i, node i ≠ 0) (size n : Nat)
    (periodic : ∀ i, node i = node (i % size)) (positive : 0 < n) :
    ringUnlink state (node 0) n = some (node 1,
      reconnect state (node 0) (node (n % size + 1)) (node 1) (node (n % size))) := by
  have successor : node (n + 1) = node (n % size + 1) := by
    calc
      node (n + 1) = node ((n + 1) % size) := periodic _
      _ = node ((n % size + 1) % size) := by rw [Nat.mod_add_mod]
      _ = node (n % size + 1) := (periodic _).symm
  rw [ringUnlink_cycle_edges state node next prev present n positive, successor]
  exact congrArg (fun last => some (node 1,
    reconnect state (node 0) (node (n % size + 1)) (node 1) last)) (periodic n)

private theorem callTail_spec (initialized : Bool) (tail : List Int) (stop : Nat) :
    callTail initialized tail stop =
      ⟨tail.take (stop + 1), decide (stop < tail.length), initialized⟩ := by
  induction tail generalizing stop with
  | nil => simp [callTail]
  | cons value tail ih =>
    cases stop with
    | zero => simp [callTail]
    | succ stop => simp [callTail, ih]

theorem ringDo_calls (values : List Int) (lazy : Bool) (stop : Nat) :
    ringDo values lazy stop =
      ⟨values.take (stop + 1), decide (stop < values.length),
        lazy && !values.isEmpty && (stop != 0)⟩ := by
  cases values with
  | nil => simp [ringDo]
  | cons root tail =>
    cases stop with
    | zero => simp [ringDo]
    | succ stop => simp [ringDo, callTail_spec]

end GoLean.Container.Ring
