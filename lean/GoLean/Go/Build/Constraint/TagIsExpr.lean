import Init.Data.BitVec.Basic

namespace GoLean.Go.Build.Constraint

/-- Go 1.27.0 go/build/constraint/expr.go:45.
A call always returns normally and leaves the receiver unchanged. -/
def tagIsExpr (receiver : Option (List (BitVec 8))) :
    Except Unit (Option (List (BitVec 8))) :=
  .ok receiver

theorem tagIsExpr_unchanged (receiver : Option (List (BitVec 8))) :
    tagIsExpr receiver = .ok receiver := rfl

/-- Go 1.27.0 go/build/constraint/expr.go:62.
The child is opaque because the method never accesses it. -/
def notIsExpr (receiver : Option α) : Except Unit (Option α) :=
  .ok receiver

theorem notIsExpr_unchanged (receiver : Option α) :
    notIsExpr receiver = .ok receiver := rfl

/-- Go 1.27.0 go/build/constraint/expr.go:84.
The two child references are opaque because the method never accesses them. -/
def andIsExpr (receiver : Option (α × α)) : Except Unit (Option (α × α)) :=
  .ok receiver

theorem andIsExpr_unchanged (receiver : Option (α × α)) :
    andIsExpr receiver = .ok receiver := rfl

/-- Go 1.27.0 go/build/constraint/expr.go:114.
The two child references are opaque because the method never accesses them. -/
def orIsExpr (receiver : Option (α × α)) : Except Unit (Option (α × α)) :=
  .ok receiver

theorem orIsExpr_unchanged (receiver : Option (α × α)) :
    orIsExpr receiver = .ok receiver := rfl

/-- Go 1.27.0 go/build/constraint/expr.go:55.
The payload of a newly allocated TagExpr, without pointer identity. -/
structure TagValue where
  bytes : List (BitVec 8)

/-- The only modeled result variant is a non-nil TagExpr. -/
def makeTag (bytes : List (BitVec 8)) : TagValue :=
  ⟨bytes⟩

theorem makeTag_bytes (bytes : List (BitVec 8)) :
    (makeTag bytes).bytes = bytes := rfl

/-- Go 1.27.0 go/build/constraint/expr.go:77.
Represents the non-nil NotExpr returned by the constructor. -/
structure NotValue (α : Type) where
  child : α

def makeNot (child : α) : NotValue α :=
  ⟨child⟩

theorem makeNot_child (child : α) :
    (makeNot child).child = child := rfl

/-- Go 1.27.0 go/build/constraint/expr.go:105–107.
The fields of a non-nil AndExpr in source order. -/
structure AndValue (α : Type) where
  left : α
  right : α

def makeAnd (left right : α) : AndValue α :=
  ⟨left, right⟩

theorem makeAnd_children (left right : α) :
    ((makeAnd left right).left, (makeAnd left right).right) = (left, right) := rfl

/-- Go 1.27.0 go/build/constraint/expr.go:135–137.
The fields of a non-nil OrExpr in source order. -/
structure OrValue (α : Type) where
  left : α
  right : α

def makeOr (left right : α) : OrValue α :=
  ⟨left, right⟩

theorem makeOr_children (left right : α) :
    ((makeOr left right).left, (makeOr left right).right) = (left, right) := rfl

end GoLean.Go.Build.Constraint
