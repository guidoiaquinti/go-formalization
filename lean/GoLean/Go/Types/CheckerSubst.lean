import GoLean.Go.Types.SubstMap

namespace GoLean.Go.Types.CheckerSubst

open GoLean.Go.Types.SubstMap (Map empty lookup)

inductive Input where
  | basic (identity : Nat)
  | param (identity : Nat)
  | other (identity : Option Nat)

def Input.identity : Input → Option Nat
  | .basic identity | .param identity => some identity
  | .other identity => identity

/-- Go 1.27.0, go/types/subst.go:50–81. Assert a context or an
expansion before examining the map. Preserve the empty-map and basic
fast paths, then look up a type parameter or delegate recursively. -/
def subst (expanding context : Bool) (input : Input) (mapping : Map)
    (delegate : Option Nat → Map → Except String (Option Nat)) : Except String (Option Nat) :=
  if !(expanding || context) then .error "assertion failed"
  else if empty mapping then .ok input.identity
  else
    match input with
    | .basic identity => .ok (some identity)
    | .param identity => .ok (some (lookup mapping identity))
    | .other identity => delegate identity mapping

theorem assertion_first (input : Input) (mapping : Map)
    (delegate : Option Nat → Map → Except String (Option Nat)) :
    subst false false input mapping delegate = .error "assertion failed" := rfl

theorem empty_preserves_input (expanding context : Bool) (input : Input)
    (delegate : Option Nat → Map → Except String (Option Nat))
    (available : (expanding || context) = true) :
    subst expanding context input [] delegate = .ok input.identity := by
  simp [subst, available, empty]

theorem basic_passthrough (expanding context : Bool) (identity : Nat) (mapping : Map)
    (delegate : Option Nat → Map → Except String (Option Nat))
    (available : (expanding || context) = true) :
    subst expanding context (.basic identity) mapping delegate = .ok (some identity) := by
  simp [subst, available, Input.identity]

theorem param_lookup (expanding context : Bool) (identity : Nat) (mapping : Map)
    (delegate : Option Nat → Map → Except String (Option Nat))
    (available : (expanding || context) = true) (nonempty : empty mapping = false) :
    subst expanding context (.param identity) mapping delegate = .ok (some (lookup mapping identity)) := by
  simp [subst, available, nonempty]

theorem recursive_result (expanding context : Bool) (identity : Option Nat) (mapping : Map)
    (delegate : Option Nat → Map → Except String (Option Nat))
    (available : (expanding || context) = true) (nonempty : empty mapping = false) :
    subst expanding context (.other identity) mapping delegate = delegate identity mapping := by
  simp [subst, available, nonempty]

end GoLean.Go.Types.CheckerSubst
