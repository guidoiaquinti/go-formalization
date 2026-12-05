namespace GoLean.Go.Types.NewContext

structure ContextView where
  locked : Bool
  typeMap : Option (List Nat)
  nextID : Nat
  originIDs : Option (List Nat)

/-- Go 1.27.0 src/go/types/context.go:58–63 explicitly allocates both
maps. Mutex and ID fields otherwise retain their zero values. -/
def newContext : ContextView := ⟨false, some [], 0, some []⟩

theorem newContext_initial :
    newContext.locked = false ∧ newContext.typeMap = some [] ∧
      newContext.nextID = 0 ∧ newContext.originIDs = some [] :=
  ⟨rfl, rfl, rfl, rfl⟩

end GoLean.Go.Types.NewContext
