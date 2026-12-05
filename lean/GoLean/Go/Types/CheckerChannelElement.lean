namespace GoLean.Go.Types.CheckerChannelElement

inductive Direction where
  | both
  | send
  | receive
  deriving DecidableEq, Repr

inductive Operation where
  | send
  | receive
  deriving DecidableEq, Repr

inductive Term where
  | nonChannel
  | channel (dir : Direction) (element : Nat)
  deriving DecidableEq, Repr

inductive Cause where
  | noSpecific
  | nonChannel
  | sendOnly
  | receiveOnly
  | elementMismatch
  deriving DecidableEq, Repr

structure Failure where
  operation : Operation
  cause : Cause
  position : Nat
  deriving DecidableEq, Repr

private def allows (op : Operation) (dir : Direction) : Bool :=
  match op, dir with
  | .receive, .send | .send, .receive => false
  | _, _ => true

private def directionError (op : Operation) : Cause :=
  match op with
  | .receive => .sendOnly
  | .send => .receiveOnly

/-- Check each term's direction before comparing its element identity with
the preceding compatible terms. A bidirectional channel adds no restriction. -/
private def candidates (op : Operation) (acc : Option Nat)
    (terms : List Term) : Except Cause Nat :=
  match terms with
  | [] => match acc with
    | none => .error .noSpecific
    | some element => .ok element
  | .nonChannel :: _ => .error .nonChannel
  | .channel dir element :: tail =>
    if allows op dir then
      if acc.any (· != element) then .error .elementMismatch
      else candidates op (some element) tail
    else .error (directionError op)

/-- Go 1.27.0, go/types/expr.go:198–234 and under.go:80–128.
Terms are resolved underlying types in the order seen by the checker. A
non-generic channel contributes one term. Empty lists have no specific
type. Element IDs represent exact Go type identity, not underlying types. -/
def checkerChanElem (op : Operation) (position : Nat) (terms : List Term) : Except Failure Nat :=
  (candidates op none terms).mapError fun cause => ⟨op, cause, position⟩

private theorem candidates_same (op : Operation) (element : Nat) (dirs : List Direction)
    (allowed : ∀ dir ∈ dirs, allows op dir = true) :
    candidates op (some element) (dirs.map (fun dir => .channel dir element)) = .ok element := by
  induction dirs with
  | nil => rfl
  | cons dir tail ih =>
    have first := allowed dir (List.mem_cons_self)
    have rest : ∀ d ∈ tail, allows op d = true :=
      fun d h => allowed d (List.mem_cons_of_mem _ h)
    simpa [candidates, first] using ih rest

theorem checkerChanElem_compatible (op : Operation) (position element : Nat)
    (first : Direction) (rest : List Direction)
    (allowed : ∀ dir ∈ first :: rest, allows op dir = true) :
    checkerChanElem op position ((first :: rest).map (fun dir => .channel dir element)) = .ok element := by
  have headOK := allowed first (List.mem_cons_self)
  have tailOK : ∀ dir ∈ rest, allows op dir = true :=
    fun d h => allowed d (List.mem_cons_of_mem _ h)
  simp [checkerChanElem, candidates, headOK, candidates_same op element rest tailOK, Except.mapError]

theorem checkerChanElem_direction (p elem : Nat) (tail : List Term) :
    checkerChanElem .send p (.channel .receive elem :: tail) = .error ⟨.send, .receiveOnly, p⟩ ∧
    checkerChanElem .receive p (.channel .send elem :: tail) = .error ⟨.receive, .sendOnly, p⟩ := by
  exact ⟨rfl, rfl⟩

theorem checkerChanElem_mismatch (op : Operation) (p one two : Nat) (left right : Direction)
    (tail : List Term) (leftOK : allows op left = true) (rightOK : allows op right = true)
    (different : one ≠ two) :
    checkerChanElem op p (.channel left one :: .channel right two :: tail) =
      .error ⟨op, .elementMismatch, p⟩ := by
  simp [checkerChanElem, candidates, leftOK, rightOK, different, Except.mapError]

theorem checkerChanElem_no_channel (op : Operation) (p : Nat) (tail : List Term) :
    checkerChanElem op p [] = .error ⟨op, .noSpecific, p⟩ ∧
    checkerChanElem op p (.nonChannel :: tail) = .error ⟨op, .nonChannel, p⟩ := by
  exact ⟨rfl, rfl⟩

end GoLean.Go.Types.CheckerChannelElement
