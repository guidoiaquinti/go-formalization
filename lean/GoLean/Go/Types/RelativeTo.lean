namespace GoLean.Go.Types.RelativeTo

structure PackageView where
  identity : Nat
  path : List Nat

inductive Outcome where
  | text (bytes : List Nat)
  | nilPackagePanic
  deriving DecidableEq

/-- Go 1.27.0, go/types/typestring.go:35–45. A nonnil reference
captures its package identity. The callback reads a different package's
path, which panics on nil just as Package.Path does. -/
def relativeTo (reference : Option Nat) : Option (Option PackageView → Outcome) :=
  reference.map fun identity other =>
    match other with
    | none => .nilPackagePanic
    | some pkg => if pkg.identity = identity then .text [] else .text pkg.path

theorem relativeTo_no_reference : relativeTo none = none := rfl

theorem relativeTo_nil_argument (identity : Nat) :
    (relativeTo (some identity)).map (fun qualify => qualify none) =
      some .nilPackagePanic := rfl

theorem relativeTo_same_package (identity : Nat) (path : List Nat) :
    (relativeTo (some identity)).map (fun qualify => qualify (some ⟨identity, path⟩)) =
      some (.text []) := by
  simp [relativeTo]

theorem relativeTo_other_package (reference identity : Nat) (path : List Nat)
    (distinct : identity ≠ reference) :
    (relativeTo (some reference)).map (fun qualify => qualify (some ⟨identity, path⟩)) =
      some (.text path) := by
  simp [relativeTo, distinct]

end GoLean.Go.Types.RelativeTo
