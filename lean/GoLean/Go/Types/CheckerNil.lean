namespace GoLean.Go.Types.CheckerNil

inductive Expression where
  | identifier (name : Nat)
  | parenthesized (body : Expression)
  | other
  deriving DecidableEq, Repr

inductive BindingKind where
  | predeclaredNil
  | ordinary
  deriving DecidableEq, Repr

structure Binding where
  name : Nat
  visibleFrom : Nat
  kind : BindingKind
  deriving DecidableEq, Repr

private def headIdentifier : Expression → Option Nat
  | .identifier name => some name
  | .parenthesized body => headIdentifier body
  | .other => none

private def resolve (name : Nat) (position : Option Nat) :
    List (List Binding) → Option BindingKind
  | [] => none
  | scope :: outer =>
    let visible := fun binding => position.all (fun p => binding.visibleFrom ≤ p)
    match scope.find? (fun b => b.name == name && visible b) with
    | some binding => some binding.kind
    | none => resolve name position outer

/-- Go 1.27.0, go/types/stmt.go:277–284 and check.go:54–74. Scope
bindings are ordered innermost first, with unique names in each scope.
Non-identifiers are tested by syntax without evaluating their values. -/
def checkerIsNil (expression : Expression) (position : Option Nat)
    (scopes : List (List Binding)) : Bool :=
  ((headIdentifier expression).bind fun name => resolve name position scopes) == some .predeclaredNil

def parentheses (depth : Nat) (expression : Expression) : Expression :=
  match depth with
  | 0 => expression
  | n + 1 => .parenthesized (parentheses n expression)

theorem checkerIsNil_parentheses (depth : Nat) (expression : Expression)
    (position : Option Nat) (scopes : List (List Binding)) :
    checkerIsNil (parentheses depth expression) position scopes =
      checkerIsNil expression position scopes := by
  induction depth with
  | zero => rfl
  | succ depth ih =>
    change checkerIsNil (parentheses depth expression) position scopes = _
    exact ih

theorem checkerIsNil_visible_shadow (name start position : Nat) (extra : List Binding)
    (outer : List (List Binding)) (visible : start ≤ position) :
    checkerIsNil (.identifier name) (some position)
      ((⟨name, start, .ordinary⟩ :: extra) :: outer) = false := by
  simp [checkerIsNil, headIdentifier, resolve, List.find?_cons, visible]

theorem checkerIsNil_before_shadow (name start position : Nat) (outer : List (List Binding))
    (notVisible : ¬start ≤ position)
    (outerNil : checkerIsNil (.identifier name) (some position) outer = true) :
    checkerIsNil (.identifier name) (some position)
      ([⟨name, start, .ordinary⟩] :: outer) = true := by
  simpa [checkerIsNil, headIdentifier, resolve, List.find?_cons, notVisible] using outerNil

theorem checkerIsNil_other (position : Option Nat) (scopes : List (List Binding)) :
    checkerIsNil .other position scopes = false := rfl

end GoLean.Go.Types.CheckerNil
