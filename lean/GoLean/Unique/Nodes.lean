namespace GoLean.Unique

inductive NodeKind where
  | entry | indirect
  deriving BEq

structure EntryNode where
  kind : NodeKind := .entry
  key : Int
  hash : Nat
  overflow : Bool := false

structure IndirectNode where
  kind : NodeKind := .indirect
  parent : Bool
  dead : Bool := false
  occupied : Nat := 0

/-- Go 1.27.0 unique/canonmap.go:315–325. The result represents the key
while its returned strong pointer remains live. -/
def newEntryNode (key : Int) (hash : Nat) : EntryNode := { key, hash }

def newIndirectNode (parent : Bool) : IndirectNode := { parent }

def indirectEmpty (node : IndirectNode) : Bool := node.occupied == 0

def nodeEntry (kind : NodeKind) : Bool := kind == .entry

def nodeIndirect (kind : NodeKind) : Bool := kind == .indirect

theorem newEntryNode_key (key : Int) (hash : Nat) : (newEntryNode key hash).key = key := rfl
theorem newIndirectNode_empty (parent : Bool) : (newIndirectNode parent).occupied = 0 := rfl
theorem indirectEmpty_used (node : IndirectNode) (h : node.occupied ≠ 0) :
    indirectEmpty node = false := by simp [indirectEmpty,h]
theorem nodeEntry_only : nodeEntry .indirect = false := rfl
theorem nodeIndirect_only : nodeIndirect .entry = false := rfl

end GoLean.Unique
