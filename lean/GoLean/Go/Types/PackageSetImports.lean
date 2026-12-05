import GoLean.Go.Types.PackageImports

namespace GoLean.Go.Types.PackageSetImports

open GoLean.Go.Types.PackageImports (ImportView)

structure PackageState (α : Type) where
  metadata : α
  imports : Option ImportView

/-- Go 1.27.0, go/types/package.go:79. A nil receiver fails; otherwise
the supplied slice header replaces the stored header. -/
def packageSetImports (state : Option (PackageState α)) (imports : Option ImportView) :
    Except Unit (PackageState α) :=
  match state with
  | none => .error ()
  | some pkg => .ok { pkg with imports }

theorem packageSetImports_nilReceiver (imports : Option ImportView) :
    packageSetImports (α := α) none imports = .error () := rfl

theorem packageSetImports_replaces (metadata : α) (previous next : Option ImportView) :
    packageSetImports (some ⟨metadata, previous⟩) next = .ok ⟨metadata, next⟩ := rfl

theorem packageSetImports_repeated (metadata : α) (previous first second : Option ImportView) :
    (do
      let pkg ← packageSetImports (some ⟨metadata, previous⟩) first
      packageSetImports (some pkg) second) = .ok ⟨metadata, second⟩ := rfl

end GoLean.Go.Types.PackageSetImports
