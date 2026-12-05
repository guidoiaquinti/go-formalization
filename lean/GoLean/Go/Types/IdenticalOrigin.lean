namespace GoLean.Go.Types.IdenticalOrigin

inductive Named where
  | declared (objectIdentity : Nat)
  | instantiated (objectIdentity declarationIdentity : Nat)

def declarationObject : Named → Nat
  | .declared objectIdentity => objectIdentity
  | .instantiated _ declarationIdentity => declarationIdentity

/-- Go 1.27.0, go/types/predicates.go:504–507 and named.go:387–392.
Resolve each original declaration, then compare TypeName object identity. -/
def identicalOrigin (left right : Named) : Bool :=
  declarationObject left == declarationObject right

theorem originals (left right : Nat) :
    identicalOrigin (.declared left) (.declared right) = true ↔ left = right := by
  simp [identicalOrigin, declarationObject]

theorem instances (left right leftOrigin rightOrigin : Nat) :
    identicalOrigin (.instantiated left leftOrigin) (.instantiated right rightOrigin) = true ↔
      leftOrigin = rightOrigin := by
  simp [identicalOrigin, declarationObject]

theorem mixed (object instanceObject instanceOrigin : Nat) :
    identicalOrigin (.declared object) (.instantiated instanceObject instanceOrigin) = true ↔
      object = instanceOrigin := by
  simp [identicalOrigin, declarationObject]

theorem symmetric (left right : Named) :
    identicalOrigin left right = identicalOrigin right left := by
  simp [identicalOrigin, BEq.comm]

end GoLean.Go.Types.IdenticalOrigin
