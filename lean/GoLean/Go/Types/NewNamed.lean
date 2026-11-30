namespace GoLean.Go.Types.NewNamed

structure Request where
  obj : Option Nat
  previousLink : Option Nat
  rhs : Option Nat
  rhsResolvesNamed : Bool
  methods : Option (List Nat)
  checker : Bool

structure Receipt where
  object : Nat
  link : Nat
  rhs : Option Nat
  methods : Option (List Nat)
  cleanupAdded : Bool
  allowNilRHS : Bool := false
  underlying : Option Nat := none
  hasUnder : Bool := false
  hasMethods : Bool := false

def checkerNewNamed (r : Request) : Option Receipt :=
  r.obj.map fun obj => ⟨obj, r.previousLink.getD 10, r.rhs, r.methods, r.checker, false, none, false, false⟩

def newNamed (r : Request) : Option Receipt := do
  if r.rhsResolvesNamed then none
  else
    let result ← checkerNewNamed {r with checker := false}
    return match r.rhs with
      | none => {result with allowNilRHS := true}
      | some u => {result with underlying := some u, hasUnder := true, hasMethods := true}

theorem checkerNewNamed_link (o : Nat) (rhs : Option Nat) (named : Bool)
    (ms : Option (List Nat)) (check : Bool) :
    (checkerNewNamed ⟨some o, none, rhs, named, ms, check⟩).map Receipt.link = some 10 := rfl

theorem checkerNewNamed_cleanup (o : Nat) (link rhs : Option Nat) (named : Bool)
    (ms : Option (List Nat)) :
    (checkerNewNamed ⟨some o, link, rhs, named, ms, true⟩).map Receipt.cleanupAdded = some true := rfl

theorem newNamed_reject (r : Request) (h : r.rhsResolvesNamed = true) :
    newNamed r = none := by simp [newNamed, h]

theorem newNamed_incomplete (o : Nat) (link : Option Nat) (methods : Option (List Nat)) :
    (newNamed ⟨some o, link, none, false, methods, false⟩).map Receipt.allowNilRHS = some true := rfl

theorem newNamed_initialized (o u : Nat) (link : Option Nat) (methods : Option (List Nat)) :
    (newNamed ⟨some o, link, some u, false, methods, false⟩).map
        (fun r => (r.underlying, r.hasUnder, r.hasMethods)) = some (some u, true, true) := rfl

end GoLean.Go.Types.NewNamed
