namespace GoLean.Go.Token

structure FileSetView where
  base : Int
  files : List Nat
  last : Option Nat

/-- Go 1.27.0 src/go/token/position.go:432–437. -/
def newFileSet : FileSetView := ⟨1, [], none⟩

/-- Go 1.27.0 src/go/token/position.go:439–447. -/
def fileSetBase (state : FileSetView) : Int := state.base

theorem newFileSet_initial :
    newFileSet.base = 1 ∧ newFileSet.files = [] ∧ newFileSet.last = none :=
  ⟨rfl, rfl, rfl⟩

theorem fileSetBase_stored (state : FileSetView) :
    fileSetBase state = state.base := rfl

end GoLean.Go.Token
