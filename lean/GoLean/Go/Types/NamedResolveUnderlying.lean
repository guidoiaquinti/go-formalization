namespace GoLean.Go.Types.NamedResolveUnderlying

/-- Chain order follows the named RHS edges after discarding transparent
    aliases. Each slot contains an already published underlying identity. -/
def resolve (terminal : Nat) : List (Option Nat) → Nat × List (Option Nat)
  | [] => (terminal, [])
  | some value :: rest => (value, some value :: rest)
  | none :: rest =>
    let (value, resolved) := resolve terminal rest
    (value, some value :: resolved)

theorem no_cached (terminal count : Nat) :
    resolve terminal (List.replicate count none) =
      (terminal, List.replicate count (some terminal)) := by
  induction count with
  | zero => rfl
  | succ count ih => simp [List.replicate_succ, resolve, ih]

theorem first_cached (terminal pending value : Nat) (rest : List (Option Nat)) :
    resolve terminal (List.replicate pending none ++ some value :: rest) =
      (value, List.replicate pending (some value) ++ some value :: rest) := by
  induction pending with
  | zero => rfl
  | succ count ih => simp [List.replicate_succ, resolve, ih]

end GoLean.Go.Types.NamedResolveUnderlying
