namespace GoLean.Sync

/-- Go 1.27.0 src/sync/poolqueue.go:251–262. The list walks from the
newest dequeue towards the oldest. Each entry is the result of its pop. -/
def poolChainPopHead (pops : List (Option α)) : Option α :=
  match pops with
  | [] => none
  | none :: rest => poolChainPopHead rest
  | some value :: _ => some value

theorem poolChainPopHead_empty (n : Nat) :
    poolChainPopHead (List.replicate n (none : Option α)) = none := by
  induction n with
  | zero => rfl
  | succ n ih => simpa [List.replicate_succ, poolChainPopHead] using ih

theorem poolChainPopHead_first (n : Nat) (value : α) (rest : List (Option α)) :
    poolChainPopHead (List.replicate n none ++ some value :: rest) = some value := by
  induction n with
  | zero => rfl
  | succ n ih => simpa [List.replicate_succ, poolChainPopHead] using ih

/-- Go 1.27.0 src/sync/poolqueue.go:264–299, in the absence of competing
consumers. Entries run oldest to newest. The count is the number unlinked. -/
def poolChainPopTail (pops : List (Option α)) : Option α × Nat :=
  match pops with
  | [] | [none] => (none, 0)
  | some value :: _ => (some value, 0)
  | none :: next :: rest =>
    let (value, removed) := poolChainPopTail (next :: rest)
    (value, removed + 1)

theorem poolChainPopTail_hit (value : α) (rest : List (Option α)) :
    poolChainPopTail (some value :: rest) = (some value, 0) := by
  cases rest <;> simp [poolChainPopTail]

theorem poolChainPopTail_skip (next : Option α) (rest : List (Option α)) :
    poolChainPopTail (none :: next :: rest) =
      let (value, removed) := poolChainPopTail (next :: rest)
      (value, removed + 1) := by
  simp [poolChainPopTail]

theorem poolChainPopTail_keepLast :
    poolChainPopTail [(none : Option α)] = (none, 0) := by
  simp [poolChainPopTail]

end GoLean.Sync
