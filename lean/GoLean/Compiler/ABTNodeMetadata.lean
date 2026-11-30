namespace GoLean.Compiler.ABTNodeMetadata

/-- Pinned Go 1.27.0 cmd/compile/internal/abt/avlint32.go:26–82, 498–581, and 822–825.
    Payload identities are tokens. Signed keys identify distinct nodes. -/
abbrev Entry := Int × Nat

inductive NodeView where
  | empty
  | node (left right : NodeView) (entry : Entry) (height : Nat)

def makeNode (key : Int) : NodeView := .node .empty .empty (key,0) 1

def dataOrNil : NodeView → Nat | .empty => 0 | .node _ _ e _ => e.2
def keyAndData : NodeView → Option Entry | .empty => none | .node _ _ e _ => some e
def height : NodeView → Nat | .empty => 0 | .node _ _ _ h => h

def isLeaf : NodeView → Bool | .node .empty .empty _ h => h == 1 | _ => false

def visitInOrder : NodeView → List Entry
  | .empty => []
  | .node l r e _ => visitInOrder l ++ e :: visitInOrder r

def find (key : Int) : NodeView → Option Entry
  | .empty => none
  | .node l r e _ =>
    if key < e.1 then find key l else if e.1 < key then find key r else some e

def minimum : NodeView → Option Entry
  | .empty => none
  | .node .empty _ e _ => some e
  | .node l _ _ _ => minimum l

def maximum : NodeView → Option Entry
  | .empty => none
  | .node _ .empty e _ => some e
  | .node _ r _ _ => maximum r

def greatestLower (key : Int) (inclusive : Bool) : NodeView → Option Entry
  | .empty => none
  | .node l r e _ =>
    if key ≤ e.1 then
      if inclusive && key == e.1 then some e else greatestLower key inclusive l
    else (greatestLower key inclusive r).or (some e)

def leastUpper (key : Int) (inclusive : Bool) : NodeView → Option Entry
  | .empty => none
  | .node l r e _ =>
    if key ≥ e.1 then
      if inclusive && key == e.1 then some e else leastUpper key inclusive r
    else (leastUpper key inclusive l).or (some e)

def nodeCopy (t : NodeView) : NodeView := t

theorem makeNode_height (key : Int) : height (makeNode key) = 1 ∧ keyAndData (makeNode key) = some (key,0) := ⟨rfl,rfl⟩
theorem dataOrNil_empty : dataOrNil .empty = 0 := rfl
theorem keyAndData_empty : keyAndData .empty = none := rfl
theorem height_empty : height .empty = 0 := rfl
theorem isLeaf_single (key : Int) : isLeaf (makeNode key) = true := rfl
theorem visitInOrder_single (key : Int) : visitInOrder (makeNode key) = [(key,0)] := rfl
theorem find_single : find 7 (makeNode 7) = some (7,0) := rfl
theorem minimum_single (key : Int) : minimum (makeNode key) = some (key,0) := rfl
theorem maximum_single (key : Int) : maximum (makeNode key) = some (key,0) := rfl
theorem greatestLower_strict : greatestLower 7 false (makeNode 7) = none := rfl
theorem leastUpper_inclusive : leastUpper 7 true (makeNode 7) = some (7,0) := rfl
theorem nodeCopy_contents (t : NodeView) : nodeCopy t = t := rfl

end GoLean.Compiler.ABTNodeMetadata
