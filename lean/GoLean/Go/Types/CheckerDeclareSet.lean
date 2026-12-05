namespace GoLean.Go.Types.CheckerDeclareSet

structure ObjectKey where
  spelling : Nat
  packagePath : Option Nat
  deriving DecidableEq, Repr

structure Object where
  key : ObjectKey
  identity : Nat
  sourcePosition : Option Nat
  deriving DecidableEq, Repr

structure ObjectSet where
  initialized : Bool
  objects : List Object
  deriving DecidableEq, Repr

inductive Diagnostic where
  | redeclared (position : Nat)
  | otherDeclaration (position : Nat)
  deriving DecidableEq, Repr

structure Declaration where
  accepted : Bool
  state : ObjectSet
  diagnostics : List Diagnostic
  deriving DecidableEq, Repr

/-- Go 1.27.0, go/types/struct.go:200–211, objset.go:21–31,
and errors.go:addAltDecl. Exported names have no package component;
unexported names retain package path identity. The incoming position
belongs to the call site and can differ from the new object's position. -/
def checkerDeclareInSet (state : ObjectSet) (position : Nat) (incoming : Object) : Declaration :=
  match state.objects.find? (fun prior => prior.key == incoming.key) with
  | none => ⟨true, ⟨true, incoming :: state.objects⟩, []⟩
  | some prior =>
    ⟨false, state, .redeclared position :: prior.sourcePosition.toList.map .otherDeclaration⟩

theorem checkerDeclareInSet_fresh (state : ObjectSet) (position : Nat) (incoming : Object)
    (fresh : state.objects.find? (fun prior => prior.key == incoming.key) = none) :
    checkerDeclareInSet state position incoming = ⟨true, ⟨true, incoming :: state.objects⟩, []⟩ := by
  simp [checkerDeclareInSet, fresh]

theorem checkerDeclareInSet_duplicate (state : ObjectSet) (position : Nat) (incoming prior : Object)
    (duplicate : state.objects.find? (fun item => item.key == incoming.key) = some prior) :
    checkerDeclareInSet state position incoming =
      ⟨false, state, .redeclared position :: prior.sourcePosition.toList.map .otherDeclaration⟩ := by
  simp [checkerDeclareInSet, duplicate]

theorem checkerDeclareInSet_local_other_package (tag one two p : Nat)
    (firstID secondID : Nat) (firstPos secondPos : Option Nat) (different : one ≠ two) :
    checkerDeclareInSet ⟨true, [⟨⟨tag, some one⟩, firstID, firstPos⟩]⟩ p
      ⟨⟨tag, some two⟩, secondID, secondPos⟩ =
      ⟨true, ⟨true, [⟨⟨tag, some two⟩, secondID, secondPos⟩,
        ⟨⟨tag, some one⟩, firstID, firstPos⟩]⟩, []⟩ := by
  simp [checkerDeclareInSet, different]

theorem checkerDeclareInSet_repeat_first (state : ObjectSet) (p q : Nat) (first duplicate : Object)
    (fresh : state.objects.find? (fun prior => prior.key == first.key) = none) (same : first.key = duplicate.key) :
    let inserted := (checkerDeclareInSet state p first).state
    checkerDeclareInSet inserted q duplicate =
      ⟨false, inserted, .redeclared q :: first.sourcePosition.toList.map .otherDeclaration⟩ := by
  rw [checkerDeclareInSet_fresh state p first fresh]
  simp [checkerDeclareInSet, same]

end GoLean.Go.Types.CheckerDeclareSet
