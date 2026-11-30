namespace GoLean.Compiler.ABTObservations

/-- The resolved in-order view of a valid compiler tree. Keys are distinct
    signed int32 values excluding the reserved minimum. Zero denotes nil data. -/
abbrev TreeView := List (Int × Nat)

def treeEmpty (t : TreeView) : Bool := t.isEmpty
def treeSingle (t : TreeView) : Bool := t.length == 1
def treeSize (t : TreeView) : Nat := t.length

/-- Go 1.27.0 cmd/compile/internal/abt/avlint32.go:52–57. -/
def treeVisit (t : TreeView) : TreeView := t

/-- Go 1.27.0 avlint32.go:86–88. Missing and stored nil data both return nil. -/
def treeFind (t : TreeView) (key : Int) : Nat :=
  ((t.find? (fun entry => entry.1 == key)).map Prod.snd).getD 0

def treeMin (t : TreeView) : Option (Int × Nat) := t.head?
def treeMax (t : TreeView) : Option (Int × Nat) := t.getLast?

/-- Go 1.27.0 avlint32.go:476–496. A missing key-data pair is absent here. -/
def treeGlb (t : TreeView) (key : Int) : Option (Int × Nat) :=
  (t.takeWhile (fun entry => entry.1 < key)).getLast?

def treeGlbEq (t : TreeView) (key : Int) : Option (Int × Nat) :=
  (t.takeWhile (fun entry => entry.1 ≤ key)).getLast?

def treeLub (t : TreeView) (key : Int) : Option (Int × Nat) :=
  t.find? (fun entry => key < entry.1)

def treeLubEq (t : TreeView) (key : Int) : Option (Int × Nat) :=
  t.find? (fun entry => key ≤ entry.1)

private def sample : TreeView := [(-2, 3), (1, 0), (5, 7)]

theorem treeEmpty_empty : treeEmpty [] = true := rfl
theorem treeSingle_single (entry : Int × Nat) : treeSingle [entry] = true := rfl
theorem treeSize_cons (entry : Int × Nat) (rest : TreeView) :
    treeSize (entry :: rest) = treeSize rest + 1 := rfl
theorem treeVisit_order (t : TreeView) : treeVisit t = t := rfl
theorem treeFind_hit : treeFind sample (-2) = 3 := rfl
theorem treeMin_first : treeMin sample = some (-2, 3) := rfl
theorem treeMax_last : treeMax sample = some (5, 7) := rfl
theorem treeGlb_excludes : treeGlb sample 1 = some (-2, 3) := by decide
theorem treeGlbEq_includes : treeGlbEq sample 1 = some (1, 0) := by decide
theorem treeLub_excludes : treeLub sample 1 = some (5, 7) := by decide
theorem treeLubEq_includes : treeLubEq sample 1 = some (1, 0) := by decide

end GoLean.Compiler.ABTObservations
