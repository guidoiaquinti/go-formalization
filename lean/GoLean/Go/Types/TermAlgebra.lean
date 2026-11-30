namespace GoLean.Go.Types.TermAlgebra

/-- The IDs denote equivalence classes for Go Identical. Spelling is
    the delegated Type.String result, and may distinguish aliases. -/
structure TypeView where
  identical : Nat
  underlying : Nat
  spelling : String

structure Term where
  tilde : Bool
  typ : Option TypeView

abbrev Set := Option Term

inductive Choice where
  | empty
  | left
  | right
  deriving DecidableEq

def termString : Set → String
  | none => "∅"
  | some t =>
    match t.typ with
    | none => "𝓤"
    | some ty => (if t.tilde then "~" else "") ++ ty.spelling

def equal (x y : Set) : Bool :=
  match x, y with
  | none, none => true
  | some x, some y =>
    match x.typ, y.typ with
    | none, none => true
    | some tx, some ty => x.tilde == y.tilde && tx.identical == ty.identical
    | _, _ => false
  | _, _ => false

/-- The callers only invoke this operation on non-sentinel terms.
    Each tilde selects the underlying class of the opposite type. -/
def disjoint (xt : Bool) (tx : TypeView) (yt : Bool) (ty : TypeView) : Bool :=
  (if yt then tx.underlying else tx.identical) != (if xt then ty.underlying else ty.identical)

def union (x y : Set) : Choice × Choice :=
  match x, y with
  | none, none => (.empty, .empty)
  | none, some _ => (.right, .empty)
  | some _, none => (.left, .empty)
  | some x, some y =>
    match x.typ, y.typ with
    | none, _ => (.left, .empty)
    | _, none => (.right, .empty)
    | some tx, some ty =>
      if disjoint x.tilde tx y.tilde ty then (.left, .right)
      else if x.tilde || !y.tilde then (.left, .empty)
      else (.right, .empty)

def intersect (x y : Set) : Choice :=
  match x, y with
  | some x, some y =>
    match x.typ, y.typ with
    | none, _ => .right
    | _, none => .left
    | some tx, some ty =>
      if disjoint x.tilde tx y.tilde ty then .empty
      else if !x.tilde || y.tilde then .left
      else .right
  | _, _ => .empty

def includes (x : Set) (t : TypeView) : Bool :=
  match x with
  | none => false
  | some x =>
    match x.typ with
    | none => true
    | some tx => tx.identical == if x.tilde then t.underlying else t.identical

def subsetOf (x y : Set) : Bool :=
  match x, y with
  | none, _ => true
  | some _, none => false
  | some x, some y =>
    match x.typ, y.typ with
    | _, none => true
    | none, some _ => false
    | some tx, some ty => !disjoint x.tilde tx y.tilde ty && (!x.tilde || y.tilde)

theorem termString_universe (tilde : Bool) : termString (some ⟨tilde, none⟩) = "𝓤" := rfl
theorem equal_universe (x y : Bool) : equal (some ⟨x, none⟩) (some ⟨y, none⟩) = true := rfl
theorem disjoint_tildeLeft (x y : TypeView) :
    disjoint true x false y = (x.identical != y.underlying) := rfl
theorem union_universe (x y : Term) (h : x.typ = none) :
    union (some x) (some y) = (.left, .empty) := by simp [union, h]
theorem intersect_universe (x y : Term) (h : x.typ = none) :
    intersect (some x) (some y) = .right := by simp [intersect, h]
theorem includes_tilde (x y : TypeView) :
    includes (some ⟨true, some x⟩) y = (x.identical == y.underlying) := rfl
theorem subsetOf_empty (y : Set) : subsetOf none y = true := by cases y <;> rfl

end GoLean.Go.Types.TermAlgebra
