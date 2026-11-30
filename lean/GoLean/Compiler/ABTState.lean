import GoLean.Compiler.ABTObservations

namespace GoLean.Compiler.ABTState

open GoLean.Compiler.ABTObservations (TreeView)

abbrev Entry := Int × Nat

/-- The normalized view separates content updates from private AVL rotation geometry. -/
def treeInsert (key : Int) (value : Nat) : TreeView → Nat × TreeView
  | [] => (0, [(key,value)])
  | entry :: rest =>
    if key < entry.1 then (0, (key,value) :: entry :: rest)
    else if key == entry.1 then (entry.2, (key,value) :: rest)
    else let (previous,tail) := treeInsert key value rest
         (previous,entry :: tail)

def treeCopy (t : TreeView) : TreeView := t

def treeDelete (key : Int) : TreeView → Nat × TreeView
  | [] => (0,[])
  | entry :: rest =>
    if key == entry.1 then (entry.2,rest)
    else let (previous,tail) := treeDelete key rest
         (previous,entry :: tail)

def treeDeleteMin : TreeView → Option Entry × TreeView
  | [] => (none,[])
  | entry :: rest => (some entry,rest)

def treeDeleteMax (t : TreeView) : Option Entry × TreeView :=
  (t.getLast?,t.take (t.length-1))

def treeIterator (t : TreeView) : List Entry := t

def treeIteratorNext : List Entry → Option Entry × List Entry
  | [] => (none,[])
  | head :: rest => (some head,rest)

def treeIteratorDone (s : List Entry) : Bool := s.isEmpty

theorem treeInsert_replaces (key : Int) (old value : Nat) (rest : TreeView) :
    treeInsert key value ((key,old) :: rest) = (old,(key,value) :: rest) := by
  simp [treeInsert]
theorem treeCopy_contents (t : TreeView) : treeCopy t = t := rfl
theorem treeDelete_hit (key : Int) (value : Nat) (rest : TreeView) :
    treeDelete key ((key,value) :: rest) = (value,rest) := by
  simp [treeDelete]
theorem treeDeleteMin_cons (a : Entry) (rest : TreeView) :
    treeDeleteMin (a :: rest) = (some a,rest) := rfl
theorem treeDeleteMax_two : treeDeleteMax [(2,7),(6,0)] = (some (6,0),[(2,7)]) := rfl
theorem treeIterator_contents (t : TreeView) : treeIterator t = t := rfl
theorem treeIteratorNext_first (a : Entry) (rest : List Entry) :
    treeIteratorNext (a :: rest) = (some a,rest) := rfl
theorem treeIteratorDone_empty (entries : List Entry) :
    treeIteratorDone entries = true ↔ entries = [] := by
  cases entries <;> simp [treeIteratorDone]

end GoLean.Compiler.ABTState
