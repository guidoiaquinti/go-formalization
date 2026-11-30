namespace GoLean.Compiler.TypeObjectLinks

structure ObjectView where
  identity : Nat
  symbol : Option Nat
  position : Nat

structure TypeView where
  object : Option ObjectView
  underlying : Option Nat

def getObj (t : TypeView) : Option Nat :=
  t.object.map (·.identity)

def getUnderlying (t : TypeView) : Option Nat :=
  t.underlying

def getSym (t : TypeView) : Option Nat × Nat :=
  match t.object with
  | none => (none, 0)
  | some o => (o.symbol, 1)

def getPos (t : TypeView) : Nat × Nat :=
  match t.object with
  | none => (0, 0)
  | some o => (o.position, 1)

theorem getObj_preservesIdentity (t : TypeView) :
    getObj t = t.object.map ObjectView.identity := rfl

theorem getUnderlying_stored (t : TypeView) :
    getUnderlying t = t.underlying := rfl

theorem getSym_dispatch (o : ObjectView) (u : Option Nat) :
    getSym ⟨none, u⟩ = (none, 0) ∧ getSym ⟨some o, u⟩ = (o.symbol, 1) := ⟨rfl, rfl⟩

theorem getPos_dispatch (o : ObjectView) (u : Option Nat) :
    getPos ⟨none, u⟩ = (0, 0) ∧ getPos ⟨some o, u⟩ = (o.position, 1) := ⟨rfl, rfl⟩

end GoLean.Compiler.TypeObjectLinks
