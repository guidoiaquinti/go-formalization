namespace GoLean.Text.Template.Parse

/-- Tree pointer identity is retained as a token, with `none` for nil.
Node identity is an abstract allocation token, independent of tree identity.
The allocation frontier bounds identity tokens of prior live nodes. -/
structure LeafNodeFields (Payload : Type) where
  tree : Option Int
  nodeType : Int
  pos : Int
  payload : Payload
  identity : Nat

/-- Go 1.27.0, src/text/template/parse/node.go:592–594. -/
def treeNewBool (tree : Option Int) (pos : Int) (value : Bool) (frontier : Nat) :
    LeafNodeFields Bool :=
  ⟨tree, 2, pos, value, frontier + 1⟩

/-- Go 1.27.0, src/text/template/parse/node.go:927–929. -/
def treeNewBreak (tree : Option Int) (pos line : Int) (frontier : Nat) :
    LeafNodeFields Int :=
  ⟨tree, 21, pos, line, frontier + 1⟩

/-- Go 1.27.0, src/text/template/parse/node.go:944–946. -/
def treeNewContinue (tree : Option Int) (pos line : Int) (frontier : Nat) :
    LeafNodeFields Int :=
  ⟨tree, 22, pos, line, frontier + 1⟩

/-- Go 1.27.0, src/text/template/parse/node.go:433–435. -/
def treeNewDot (tree : Option Int) (pos : Int) (frontier : Nat) :
    LeafNodeFields Unit :=
  ⟨tree, 5, pos, (), frontier + 1⟩

/-- Go 1.27.0, src/text/template/parse/node.go:791–793. -/
def treeNewEnd (tree : Option Int) (pos : Int) (frontier : Nat) :
    LeafNodeFields Unit :=
  ⟨tree, 7, pos, (), frontier + 1⟩

theorem treeNewBool_spec (tree : Option Int) (pos : Int) (value : Bool) (frontier : Nat) :
    treeNewBool tree pos value frontier = ⟨tree, 2, pos, value, frontier + 1⟩ := rfl

theorem treeNewBreak_spec (tree : Option Int) (pos line : Int) (frontier : Nat) :
    treeNewBreak tree pos line frontier = ⟨tree, 21, pos, line, frontier + 1⟩ := rfl

theorem treeNewContinue_spec (tree : Option Int) (pos line : Int) (frontier : Nat) :
    treeNewContinue tree pos line frontier = ⟨tree, 22, pos, line, frontier + 1⟩ := rfl

theorem treeNewDot_spec (tree : Option Int) (pos : Int) (frontier : Nat) :
    treeNewDot tree pos frontier = ⟨tree, 5, pos, (), frontier + 1⟩ := rfl

theorem treeNewEnd_spec (tree : Option Int) (pos : Int) (frontier : Nat) :
    treeNewEnd tree pos frontier = ⟨tree, 7, pos, (), frontier + 1⟩ := rfl

theorem treeNewBool_fresh (tree : Option Int) (pos : Int) (value : Bool) (frontier old : Nat)
    (live : old ≤ frontier) : old < (treeNewBool tree pos value frontier).identity :=
  Nat.lt_succ_of_le live

theorem treeNewBreak_fresh (tree : Option Int) (pos line : Int) (frontier old : Nat)
    (live : old ≤ frontier) : old < (treeNewBreak tree pos line frontier).identity :=
  Nat.lt_succ_of_le live

theorem treeNewContinue_fresh (tree : Option Int) (pos line : Int) (frontier old : Nat)
    (live : old ≤ frontier) : old < (treeNewContinue tree pos line frontier).identity :=
  Nat.lt_succ_of_le live

theorem treeNewDot_fresh (tree : Option Int) (pos : Int) (frontier old : Nat)
    (live : old ≤ frontier) : old < (treeNewDot tree pos frontier).identity :=
  Nat.lt_succ_of_le live

theorem treeNewEnd_fresh (tree : Option Int) (pos : Int) (frontier old : Nat)
    (live : old ≤ frontier) : old < (treeNewEnd tree pos frontier).identity :=
  Nat.lt_succ_of_le live

end GoLean.Text.Template.Parse
