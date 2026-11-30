namespace GoLean.Go.Types.TypeParamState

/-- Identity tokens summarize Go Type links. An implicit wrapper is fresh
    relative to the original concrete type. -/
inductive Bound where
  | none
  | invalid (identity : Nat)
  | interface (identity underlying : Nat)
  | parameter (identity : Nat)
  | concrete (identity : Nat)
  | implicit (embedded : Nat)

def Bound.receipt : Bound → Nat
  | .none => 0
  | .invalid id | .interface id _ | .parameter id | .concrete id => id
  | .implicit _ => 7

structure Param where
  obj : Nat
  index : Int
  bound : Bound

/-- typeparam.go:114–149. Zero stands for the shared empty interface;
    none stands for a nil bound whose underlying lookup panics. -/
def iface (p : Param) : Option (Nat × Param) :=
  match p.bound with
  | .none => none
  | .invalid _ | .parameter _ => some (0, p)
  | .interface _ underlying => some (underlying, p)
  | .implicit _ => some (7, p)
  | .concrete id => some (7, {p with bound := .implicit id})

def newTypeParam (obj : Nat) (bound : Bound) (linked : Option Nat) : Param × Nat :=
  let p : Param := ⟨obj, -1, bound⟩
  (((iface p).map Prod.snd).getD p, linked.getD obj)

def obj (p : Param) := p.obj
def index (p : Param) := p.index
def constraint (p : Param) := p.bound.receipt
def underlying (p : Param) := (iface p).map Prod.fst

def setConstraint (p : Param) (bound : Bound) : Option Param :=
  (iface {p with bound := bound}).map Prod.snd

theorem iface_wraps (o : Nat) (i : Int) (id : Nat) :
    iface ⟨o, i, .concrete id⟩ = some (7, ⟨o, i, .implicit id⟩) := rfl

theorem newTypeParam_initial (o : Nat) :
    newTypeParam o .none none = (⟨o, -1, .none⟩, o) := rfl

theorem newTypeParam_wraps (o id link : Nat) :
    newTypeParam o (.concrete id) (some link) = (⟨o, -1, .implicit id⟩, link) := rfl

theorem obj_stored (o : Nat) (i : Int) (b : Bound) : obj ⟨o, i, b⟩ = o := rfl
theorem index_stored (o : Nat) (i : Int) (b : Bound) : index ⟨o, i, b⟩ = i := rfl
theorem constraint_wrapped (o : Nat) (i : Int) (e : Nat) :
    constraint ⟨o, i, .implicit e⟩ = 7 := rfl

theorem underlying_interface (o : Nat) (i : Int) (id u : Nat) :
    underlying ⟨o, i, .interface id u⟩ = some u := rfl

theorem setConstraint_nil (p : Param) : setConstraint p .none = none := rfl
theorem setConstraint_wraps (p : Param) (id : Nat) :
    setConstraint p (.concrete id) = some {p with bound := .implicit id} := rfl

end GoLean.Go.Types.TypeParamState
