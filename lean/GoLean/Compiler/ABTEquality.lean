import GoLean.Compiler.ABTState

namespace GoLean.Compiler.ABTEquality

/-- In-order node observations for Go 1.27.0 avlint32.go:322–396.
    Identities track short-circuiting on shared tree nodes. -/
structure NodeView where
  key : Int
  payload : Int
  identity : Nat

abbrev Call := Int × Int
abbrev Comparator := Int → Int → Option Bool

private def compareNodes (compare : Comparator) :
    List NodeView → List NodeView → Option Bool × List Call
  | [], [] => (some true, [])
  | [], _ :: _ | _ :: _, [] => (some false, [])
  | a :: as, b :: bs =>
    if a.identity == b.identity then compareNodes compare as bs
    else if a.key != b.key then (some false, [])
    else
      let call := (a.payload, b.payload)
      match compare a.payload b.payload with
      | some true => let (result, calls) := compareNodes compare as bs
                     (result, call :: calls)
      | result => (result, [call])

def nodeEquiv (sharedRoot : Bool) (compare : Comparator) (left right : List NodeView) :
    Option Bool × List Call :=
  if sharedRoot then (some true, []) else compareNodes compare left right

def nodeEquals (sharedRoot : Bool) (left right : List NodeView) : Bool :=
  ((nodeEquiv sharedRoot (fun a b => some (a == b)) left right).1).getD false

def treeEquals (sameTree sharedRoot : Bool) (left right : List NodeView) : Bool :=
  if sameTree then true
  else if left.length != right.length then false
  else nodeEquals sharedRoot left right

def treeEquiv (sameTree sharedRoot : Bool) (compare : Comparator) (left right : List NodeView) :
    Option Bool × List Call :=
  if sameTree then (some true, [])
  else if left.length != right.length then (some false, [])
  else nodeEquiv sharedRoot compare left right

def treeString (nodes : List NodeView) : String :=
  String.intercalate "; " (nodes.map fun n => s!"{n.key}:{n.payload}")

theorem treeEquals_same (root : Bool) (left right : List NodeView) :
    treeEquals true root left right = true := rfl

theorem treeEquiv_different_size (root : Bool) (compare : Comparator)
    (left right : List NodeView) (h : left.length ≠ right.length) :
    treeEquiv false root compare left right = (some false, []) := by
  simp [treeEquiv, h]

theorem nodeEquals_shared (left right : List NodeView) :
    nodeEquals true left right = true := rfl

theorem nodeEquiv_shared (compare : Comparator) (left right : List NodeView) :
    nodeEquiv true compare left right = (some true, []) := rfl

theorem treeString_pair :
    treeString [⟨-4, 7, 1⟩, ⟨3, -1, 2⟩] = "-4:7; 3:-1" := rfl

end GoLean.Compiler.ABTEquality
