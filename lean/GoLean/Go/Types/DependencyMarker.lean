namespace GoLean.Go.Types.DependencyMarker

/-- Go 1.27.0 go/types/object.go:235. The empty body leaves the caller's
receiver state intact. None represents a typed nil pointer. -/
def constIsDependency (receiver : Option α) : Option α :=
  receiver

/-- Go 1.27.0 go/types/object.go:490. -/
def funcIsDependency (receiver : Option α) : Option α :=
  receiver

/-- Go 1.27.0 go/types/object.go:395. -/
def varIsDependency (receiver : Option α) : Option α :=
  receiver

theorem constIsDependency_preserves (receiver : Option α) :
    constIsDependency receiver = receiver := rfl

theorem funcIsDependency_preserves (receiver : Option α) :
    funcIsDependency receiver = receiver := rfl

theorem varIsDependency_preserves (receiver : Option α) :
    varIsDependency receiver = receiver := rfl

end GoLean.Go.Types.DependencyMarker
