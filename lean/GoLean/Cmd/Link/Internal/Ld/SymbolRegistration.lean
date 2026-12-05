namespace GoLean.Cmd.Link.Internal.Ld.SymbolRegistration

structure State where
  ordered : List Nat
  next : Nat
  counts : List Nat
  dynIDs : List Int
  labels : List Bool

def empty : State :=
  ⟨[], 0, [0, 0, 0], List.replicate 6 (-1), List.replicate 6 false⟩

private def symKind (undefined exported : Bool) : Nat :=
  if undefined then 2 else if exported then 1 else 0

/-- Go 1.27.0 src/cmd/link/internal/ld/macho.go:1037–1042. Assign a
dynamic index, append the symbol and increment its class count. Repeated
registration appends another entry and replaces the symbol's current index. -/
def addMachoSym (state : State) (symbol : Nat) (undefined exported : Bool) : State :=
  let kind := symKind undefined exported
  ⟨state.ordered ++ [symbol], state.next+1, state.counts.set kind (state.counts[kind]!+1),
    state.dynIDs.set symbol state.next, state.labels⟩

/-- Go 1.27.0 src/cmd/link/internal/ld/pe.go:878–880. Mark a COFF label. -/
def addPELabelSym (state : State) (symbol : Nat) : State :=
  {state with labels := state.labels.set symbol true}

theorem addMachoSym_next (state : State) (symbol : Nat) (undefined exported : Bool) :
    (addMachoSym state symbol undefined exported).next = state.next+1 := rfl
theorem addPELabelSym_order (state : State) (symbol : Nat) :
    (addPELabelSym state symbol).ordered = state.ordered := rfl

end GoLean.Cmd.Link.Internal.Ld.SymbolRegistration
