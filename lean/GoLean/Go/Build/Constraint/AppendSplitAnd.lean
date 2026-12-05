namespace GoLean.Go.Build.Constraint

/-- Branches represent the operator being split. Other expressions are opaque references. -/
inductive SplitTree where
  | leaf (reference : Nat)
  | branch (left right : SplitTree)

/-- Go 1.27.0 go/build/constraint/expr.go:578–585. -/
def appendSplitAnd (initial : List Nat) : SplitTree → List Nat
  | .leaf reference => initial ++ [reference]
  | .branch left right => appendSplitAnd (appendSplitAnd initial left) right

def SplitTree.leaves : SplitTree → List Nat
  | .leaf reference => [reference]
  | .branch left right => left.leaves ++ right.leaves

theorem appendSplitAnd_leaves (tree : SplitTree) (initial : List Nat) :
    appendSplitAnd initial tree = initial ++ tree.leaves := by
  induction tree generalizing initial with
  | leaf => rfl
  | branch left right ihLeft ihRight =>
    simp [appendSplitAnd, SplitTree.leaves, ihLeft, ihRight, List.append_assoc]

/-- Go 1.27.0 go/build/constraint/expr.go:589–596.
Here a branch represents an OrExpr rather than an AndExpr. -/
def appendSplitOr (initial : List Nat) (tree : SplitTree) : List Nat :=
  appendSplitAnd initial tree

theorem appendSplitOr_leaves (tree : SplitTree) (initial : List Nat) :
    appendSplitOr initial tree = initial ++ tree.leaves :=
  appendSplitAnd_leaves tree initial

end GoLean.Go.Build.Constraint
