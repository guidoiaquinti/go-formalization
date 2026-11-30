import GoLean.Go.Types.ScopeLookup

namespace GoLean.Go.Types.CheckerScopes

structure OpenedScope where
  parent : Nat
  number : Nat
  start : Nat
  finish : Nat
  childrenAfter : Nat
  recorded : Bool
  comment : String

/-- Go 1.27.0 go/types/stmt.go:155–160 and scope.go:38–45.
    Parent tokens zero and two denote nil and Universe respectively. -/
def openScope (parent childCount : Nat) (node : Option (Nat × Nat))
    (recording : Bool) (comment : String) : Option OpenedScope := do
  let (start, finish) ← node
  let attaches := parent == 1
  let number := if attaches then childCount + 1 else 0
  return ⟨parent, number, start, finish, childCount + (if attaches then 1 else 0), recording, comment⟩

theorem openScope_universe (n start finish : Nat) (recording : Bool) (comment : String) :
    (openScope 2 n (some (start, finish)) recording comment).map OpenedScope.childrenAfter =
      some n := rfl

/-- Go 1.27.0 go/types/stmt.go:161–163. None denotes a nil current scope. -/
def closeScope (current : Option Nat) : Option Nat := current

theorem closeScope_nil : closeScope none = none := rfl

/-- Go 1.27.0 go/types/recording.go:189–195. None denotes an assertion. -/
def recordScope (nodePresent scopePresent recording : Bool) (old new : Nat) : Option Nat :=
  if !nodePresent || !scopePresent then none
  else some (if recording then new else old)

theorem recordScope_nil_scope (node recording : Bool) (old new : Nat) :
    recordScope node false recording old new = none := by cases node <;> rfl

open GoLean.Go.Types.ScopeLookup (Object lookupParent)

/-- Go 1.27.0 go/types/check.go:62–69. The environment supplies the chain
    and expression position to the same visibility rule as LookupParent. -/
def lookupScope (scopes : List (Nat × Option Object)) (position : Nat) :=
  lookupParent scopes position

/-- Go 1.27.0 go/types/check.go:72–75. -/
def lookup (scopes : List (Nat × Option Object)) (position : Nat) : Option Nat :=
  (lookupScope scopes position).map Prod.snd

theorem lookupScope_no_chain (position : Nat) : lookupScope [] position = none := rfl

theorem lookup_returns_object (scopes : List (Nat × Option Object)) (position : Nat) :
    lookup scopes position = (lookupScope scopes position).map Prod.snd := rfl

end GoLean.Go.Types.CheckerScopes
