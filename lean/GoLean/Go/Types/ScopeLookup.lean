namespace GoLean.Go.Types.ScopeLookup

inductive Binding where
  | empty | object | lazy
  deriving DecidableEq

structure ScopeMap where
  initialized : Bool
  current : Binding
  other : Binding

/-- Go 1.27.0 go/types/scope.go:125–130. The fixture projects the
    selected key and one independent key. -/
def insert (scope : ScopeMap) (obj : Binding) : ScopeMap :=
  {scope with initialized := true, current := obj}

theorem insert_preserves_unrelated (scope : ScopeMap) (obj : Binding) :
    (insert scope obj).other = scope.other := rfl

/-- Go 1.27.0 go/types/scope.go:117–123. Checks the existing slot without resolving it. -/
def insertLazy (scope : ScopeMap) : Bool × ScopeMap :=
  if scope.current = .empty then (true, insert scope .lazy) else (false, scope)

theorem insertLazy_rejects_lazy (scope : ScopeMap) (bound : scope.current = .lazy) :
    insertLazy scope = (false, scope) := by simp [insertLazy, bound]

inductive Outcome where
  | noObject | object | recursive | unexpectedName | nilCallbackResult | callbackPanic
  deriving DecidableEq

structure LazyState where
  attempted : Bool
  objectParent : Option Nat

inductive Slot where
  | eager (objectPresent : Bool)
  | lazy (state : LazyState)

/-- Go 1.27.0 go/types/scope.go:175–196, sequential calls after recovery.
    sync.Once consumes its attempt even when validation or the callback panics. -/
def resolve (slot : Slot) (owner : Nat) (callback : Outcome) (originalParent : Nat) :
    Outcome × Slot × Nat :=
  match slot with
  | .eager present => (if present then .object else .noObject, slot, 0)
  | .lazy state =>
    if state.attempted then
      (if state.objectParent.isSome then .object else .noObject, slot, 0)
    else if callback = .object then
      let parent := if originalParent == 0 then owner else originalParent
      (.object, .lazy ⟨true, some parent⟩, 1)
    else
      (callback, .lazy ⟨true, none⟩, 1)

theorem resolve_after_failure (owner parent : Nat) (callback : Outcome) :
    resolve (.lazy ⟨true, none⟩) owner callback parent =
      (.noObject, .lazy ⟨true, none⟩, 0) := rfl

structure Object where
  id : Nat
  scopePos : Nat

/-- Go 1.27.0 go/types/scope2.go:24–32, given each scope's resolved lookup. -/
def lookupParent (scopes : List (Nat × Option Object)) (pos : Nat) : Option (Nat × Nat) :=
  scopes.findSome? fun (scope, object) => do
    let o ← object
    if pos == 0 || o.scopePos ≤ pos then some (scope, o.id) else none

theorem lookupParent_noPos (scope : Nat) (o : Object) (rest : List (Nat × Option Object)) :
    lookupParent ((scope, some o) :: rest) 0 = some (scope, o.id) := rfl

end GoLean.Go.Types.ScopeLookup
