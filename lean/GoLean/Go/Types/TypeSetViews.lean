namespace GoLean.Go.Types.TypeSetViews

structure Term where
  identity : Nat
  typ : Nat
  unaliased : Nat
  underlying : Nat
  tilde : Bool

/-- nil represents the all-types term list, while some [] is the empty list. -/
structure TypeSet where
  terms : Option (List Term)
  comparable : Bool
  methods : Nat

def isEmpty (s : TypeSet) := s.terms.any List.isEmpty
def isMethodSet (s : TypeSet) := !s.comparable && s.terms.isNone
def isAll (s : TypeSet) := isMethodSet s && s.methods == 0
def hasTerms (s : TypeSet) := s.terms.any fun ts => !ts.isEmpty

private def visit (xs : List α) (stop : Nat) : Bool × List α :=
  (xs.length ≤ stop, xs.take (stop + 1))

private def traversable (s : TypeSet) : List (Option Term) :=
  if hasTerms s then (s.terms.getD []).map some else [none]

/-- The callback returns false at index stop, or always true if stop is out of range. -/
def isTerms (s : TypeSet) (stop : Nat) : Bool × List (Option Term) :=
  visit (traversable s) stop

def all (s : TypeSet) (stop : Nat) : Bool × List (Nat × Nat) :=
  visit ((traversable s).map fun
    | none => (0, 0)
    | some t => (t.typ, if t.tilde then t.unaliased else t.underlying)) stop

def parameterIs (s : TypeSet) (stop : Nat) := isTerms s stop
def parameterTypeset (s : TypeSet) (stop : Nat) := all s stop

theorem isEmpty_bottom (c : Bool) (m : Nat) : isEmpty ⟨some [], c, m⟩ = true := rfl
theorem isMethodSet_top (m : Nat) : isMethodSet ⟨none, false, m⟩ = true := rfl
theorem isAll_withoutMethods : isAll ⟨none, false, 0⟩ = true := rfl
theorem hasTerms_nonempty (t : Term) (rest : List Term) (c : Bool) (m : Nat) :
    hasTerms ⟨some (t :: rest), c, m⟩ = true := rfl
theorem isTerms_stop_top (c : Bool) (m : Nat) :
    isTerms ⟨none, c, m⟩ 0 = (false, [none]) := rfl
theorem all_stop_first (t : Term) (rest : List Term) (c : Bool) (m : Nat) :
    all ⟨some (t :: rest), c, m⟩ 0 =
      (false, [(t.typ, if t.tilde then t.unaliased else t.underlying)]) := rfl
theorem parameterIs_delegates (s : TypeSet) (stop : Nat) :
    parameterIs s stop = isTerms s stop := rfl
theorem parameterTypeset_delegates (s : TypeSet) (stop : Nat) :
    parameterTypeset s stop = all s stop := rfl

end GoLean.Go.Types.TypeSetViews
