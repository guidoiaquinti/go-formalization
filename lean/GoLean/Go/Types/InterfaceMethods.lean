import GoLean.Go.Types.TypeSetMethods
import GoLean.Go.Types.TypeSetViews

namespace GoLean.Go.Types.InterfaceMethods

open GoLean.Go.Types

structure Set where
  identity : Nat
  methods : List TypeSetMethods.Method
  terms : Option (List Bool)
  comparable : Bool

def top : Set := ⟨0, [], none, false⟩

structure State where
  complete : Bool
  cached : Option Set
  pending : Set
  hasChecker : Bool
  hasPositions : Bool

/-- Go 1.27.0 go/types/interface.go:29 and typeset.go:155–171.
    The completed result is supplied by the underlying type-set computation. -/
def typeSet (s : State) : Set × State :=
  match s.cached with
  | some cached => (cached, s)
  | none => if s.complete then (s.pending, {s with cached := some s.pending}) else (top, s)

theorem typeSet_incomplete (pending : Set) (check positions : Bool) :
    typeSet ⟨false, none, pending, check, positions⟩ =
      (top, ⟨false, none, pending, check, positions⟩) := rfl

/-- Go 1.27.0 go/types/interface.go:139–145. -/
def complete (s : State) : State := (typeSet {s with complete := true}).2

theorem complete_sets_flag (s : State) : (complete s).complete = true := by
  cases s with
  | mk c cache pending checker positions =>
    cases cache <;> rfl

/-- Go 1.27.0 go/types/interface.go:153–158. -/
def cleanup (s : State) : State :=
  {(typeSet s).2 with hasChecker := false, hasPositions := false}

theorem cleanup_clears (s : State) :
    (cleanup s).hasChecker = false ∧ (cleanup s).hasPositions = false := ⟨rfl, rfl⟩

private def view (s : Set) : TypeSetViews.TypeSet :=
  ⟨s.terms.map (List.map fun _ => ⟨0,0,0,0,false⟩), s.comparable, s.methods.length⟩

def numMethods (s : State) : Nat × State :=
  let (t, next) := typeSet s
  (TypeSetMethods.numMethods t.methods, next)

def method (s : State) (i : Int) : Option TypeSetMethods.Method × State :=
  let (t, next) := typeSet s
  (TypeSetMethods.method t.methods i, next)

def methods (s : State) (stop : Nat) : List TypeSetMethods.Method × State :=
  let (t, next) := typeSet s
  (t.methods.take (stop + 1), next)

def empty (s : State) : Bool × State :=
  let (t, next) := typeSet s
  (TypeSetViews.isAll (view t), next)

def isMethodSet (s : State) : Bool × State :=
  let (t, next) := typeSet s
  (TypeSetViews.isMethodSet (view t), next)

def isComparable (s : State) : Bool × State :=
  let (t, next) := typeSet s
  let yes := match t.terms with
    | none => t.comparable
    | some terms => !terms.isEmpty && terms.all id
  (yes, next)

theorem numMethods_pending (t : Set) (check positions : Bool) :
    (numMethods ⟨false, none, t, check, positions⟩).1 = 0 := rfl
theorem method_pending (t : Set) (check positions : Bool) :
    (method ⟨false, none, t, check, positions⟩ 0).1 = none := rfl
theorem methods_early (m : TypeSetMethods.Method) (rest : List TypeSetMethods.Method)
    (id : Nat) (c : Bool) (terms : Option (List Bool)) :
    (methods ⟨true, none, ⟨id, m :: rest, terms, c⟩, false, false⟩ 0).1 = [m] := rfl
theorem empty_pending (t : Set) (c p : Bool) :
    (empty ⟨false, none, t, c, p⟩).1 = true := rfl
theorem isMethodSet_pending (t : Set) (c p : Bool) :
    (isMethodSet ⟨false, none, t, c, p⟩).1 = true := rfl
theorem isComparable_pending (t : Set) (c p : Bool) :
    (isComparable ⟨false, none, t, c, p⟩).1 = false := rfl

end GoLean.Go.Types.InterfaceMethods
