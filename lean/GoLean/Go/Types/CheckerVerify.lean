namespace GoLean.Go.Types.CheckerVerify

inductive Result where
  | success
  | failure (index : Nat) (cause : String)
  | assertion (stage : String)

def verifyBounds (context : Bool) (index : Nat) : List (Option String) → Nat × Result
  | [] => (index, .success)
  | cause :: rest =>
    if !context then (index + 1, .assertion "context")
    else
      match cause with
      | some message => (index + 1, .failure index message)
      | none => verifyBounds context (index + 1) rest

/-- Go 1.27.0, go/types/instantiate.go:218–239. Building the
substitution map checks arity before checking any bound. Each visited
parameter normalizes its bound, then substitutes and checks it against
the indexed argument. A projected cause terminates the scan. -/
def verify (context : Bool) (argumentCount : Nat) (outcomes : List (Option String)) :
    Nat × Result :=
  if outcomes.length != argumentCount then (0, .assertion "arity")
  else verifyBounds context 0 outcomes

private theorem verifyBounds_skip (passed : Nat) (rest : List (Option String)) (index : Nat) :
    verifyBounds true index (List.replicate passed none ++ rest) =
      verifyBounds true (index + passed) rest := by
  induction passed generalizing index with
  | zero => simp
  | succ n ih =>
    rw [List.replicate_succ, List.cons_append]
    change verifyBounds true (index + 1) (List.replicate n none ++ rest) =
      verifyBounds true (index + (n + 1)) rest
    rw [ih]
    congr 1
    omega

theorem first_failure (passed : Nat) (cause : String) (rest : List (Option String)) :
    let outcomes := List.replicate passed none ++ some cause :: rest
    verify true outcomes.length outcomes = (passed + 1, .failure passed cause) := by
  simp [verify, verifyBounds_skip, verifyBounds]

theorem all_satisfied (length : Nat) :
    verify true length (List.replicate length none) = (length, .success) := by
  have equation := verifyBounds_skip length [] 0
  simpa [verify, verifyBounds] using equation

theorem arity_first (context : Bool) (count : Nat) (outcomes : List (Option String))
    (different : outcomes.length ≠ count) :
    verify context count outcomes = (0, .assertion "arity") := by
  simp [verify, different]

theorem missing_context (first : Option String) (rest : List (Option String)) :
    verify false (rest.length + 1) (first :: rest) = (1, .assertion "context") := by
  simp [verify, verifyBounds]

theorem empty_success (context : Bool) :
    verify context 0 [] = (0, .success) := rfl

end GoLean.Go.Types.CheckerVerify
