namespace GoLean.Go.Types.LazyStubs

/-- Optional receiver state. Scope, cached object, and resolution status
    are represented by identity receipts in the replay. -/
structure Receiver where
  scopeId : Nat
  objectId : Nat
  resolved : Bool

abbrev State := Option Receiver

structure Outcome where
  panicMessage : String
  after : State

private def unreachable (receiver : State) : Outcome :=
  ⟨"unreachable", receiver⟩

def parent := unreachable
def pos := unreachable
def pkg := unreachable
def name := unreachable
def type := unreachable
def exported := unreachable
def id := unreachable
def string := unreachable
def order := unreachable
def setType (receiver : State) (_ : Nat) := unreachable receiver
def setOrder (receiver : State) (_ : Nat) := unreachable receiver
def setParent (receiver : State) (_ : Nat) := unreachable receiver
def sameId (receiver : State) (_ : Nat) (_ : String) (_ : Bool) := unreachable receiver
def scopePos := unreachable
def setScopePos (receiver : State) (_ : Nat) := unreachable receiver

theorem parent_unreachable (r : State) : parent r = ⟨"unreachable",r⟩ := rfl
theorem pos_unreachable (r : State) : pos r = ⟨"unreachable",r⟩ := rfl
theorem pkg_unreachable (r : State) : pkg r = ⟨"unreachable",r⟩ := rfl
theorem name_unreachable (r : State) : name r = ⟨"unreachable",r⟩ := rfl
theorem type_unreachable (r : State) : type r = ⟨"unreachable",r⟩ := rfl
theorem exported_unreachable (r : State) : exported r = ⟨"unreachable",r⟩ := rfl
theorem id_unreachable (r : State) : id r = ⟨"unreachable",r⟩ := rfl
theorem string_unreachable (r : State) : string r = ⟨"unreachable",r⟩ := rfl
theorem order_unreachable (r : State) : order r = ⟨"unreachable",r⟩ := rfl
theorem setType_unreachable (r : State) (a : Nat) : setType r a = ⟨"unreachable",r⟩ := rfl
theorem setOrder_unreachable (r : State) (a : Nat) : setOrder r a = ⟨"unreachable",r⟩ := rfl
theorem setParent_unreachable (r : State) (a : Nat) : setParent r a = ⟨"unreachable",r⟩ := rfl
theorem sameId_unreachable (r : State) (p : Nat) (n : String) (f : Bool) :
    sameId r p n f = ⟨"unreachable",r⟩ := rfl
theorem scopePos_unreachable (r : State) : scopePos r = ⟨"unreachable",r⟩ := rfl
theorem setScopePos_unreachable (r : State) (a : Nat) : setScopePos r a = ⟨"unreachable",r⟩ := rfl

end GoLean.Go.Types.LazyStubs
