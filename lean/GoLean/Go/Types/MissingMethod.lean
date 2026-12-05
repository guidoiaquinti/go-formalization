namespace GoLean.Go.Types.MissingMethod

inductive Offered where
  | absent
  | method (signature : Nat)
  | pointerOnly
  | field
  | ambiguous

/-- Go 1.27.0 src/go/types/lookup.go:368 and 381–528. Input requirements
are in target method-set order. Each offered entry is a resolved lookup. -/
def missingMethod (interfaceSource static : Bool) :
    List (Nat × Nat × Offered) → Option (Nat × Bool)
  | [] => none
  | (id, want, offered) :: rest =>
    match offered with
    | .method got =>
      if got == want then missingMethod interfaceSource static rest else some (id, true)
    | .absent =>
      if interfaceSource && !static then missingMethod interfaceSource static rest else some (id, false)
    | .pointerOnly => some (id, true)
    | .field | .ambiguous => some (id, false)

theorem missingMethod_dynamic_absent (id sig : Nat) (rest : List (Nat × Nat × Offered)) :
    missingMethod true false ((id, sig, .absent) :: rest) = missingMethod true false rest := rfl

theorem missingMethod_pointer (id sig : Nat) (static : Bool) (rest : List (Nat × Nat × Offered)) :
    missingMethod false static ((id, sig, .pointerOnly) :: rest) = some (id, true) := rfl

end GoLean.Go.Types.MissingMethod
