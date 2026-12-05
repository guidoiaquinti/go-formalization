namespace GoLean.Go.Token

structure FileKey where
  start : Int
  finish : Int
  deriving DecidableEq

/-- Go 1.27.0 src/go/token/tree.go:53–55. -/
def fileKey (base size : Int) : FileKey := ⟨base, base + size⟩

/-- Go 1.27.0 src/go/token/tree.go:66–74. Endpoints are inclusive. -/
def compareKey (x y : FileKey) : Int :=
  if x.finish < y.start then -1
  else if y.finish < x.start then 1
  else 0

inductive SearchTree where
  | empty
  | node (id : Nat) (key : FileKey) (left right : SearchTree)

structure Location where
  found : Nat
  parent : Nat
  field : Nat

private def locateFrom (query : FileKey) (parent field : Nat) : SearchTree → Location
  | .empty => ⟨0, parent, field⟩
  | .node id key left right =>
    let sign := compareKey query key
    if sign < 0 then locateFrom query id 1 left
    else if sign > 0 then locateFrom query id 2 right
    else ⟨id, parent, field⟩

/-- Go 1.27.0 src/go/token/tree.go:112–128. Field zero denotes
the root link; one and two denote the parent's left and right links. -/
def treeLocate (tree : SearchTree) (query : FileKey) : Location := locateFrom query 0 0 tree

theorem fileKey_bounds (base size : Int) : fileKey base size = ⟨base, base + size⟩ := rfl
theorem compareKey_touch : compareKey ⟨1, 4⟩ ⟨4, 8⟩ = 0 := rfl
theorem treeLocate_empty (query : FileKey) : treeLocate .empty query = ⟨0, 0, 0⟩ := rfl

end GoLean.Go.Token
