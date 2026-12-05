namespace GoLean.Go.Token

structure FileView where
  name : List Nat
  base : Int
  size : Int

/-- Go 1.27.0 src/go/token/position.go:125–128. The outer option
represents a nil file receiver and therefore a field access panic. -/
def fileBase (file : Option FileView) : Option Int :=
  file.map FileView.base

theorem fileBase_stored (file : FileView) : fileBase (some file) = some file.base := rfl
theorem fileBase_nil : fileBase none = none := rfl

/-- Go 1.27.0 src/go/token/position.go:120–123. The name is a byte string. -/
def fileName (file : Option FileView) : Option (List Nat) :=
  file.map FileView.name

/-- Go 1.27.0 src/go/token/position.go:130–133. -/
def fileSize (file : Option FileView) : Option Int :=
  file.map FileView.size

theorem fileName_stored (file : FileView) : fileName (some file) = some file.name := rfl
theorem fileName_nil : fileName none = none := rfl
theorem fileSize_stored (file : FileView) : fileSize (some file) = some file.size := rfl
theorem fileSize_nil : fileSize none = none := rfl

end GoLean.Go.Token
