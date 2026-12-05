namespace GoLean.Container.LinkedList

structure InsertionNode where
  prev : Nat := 0
  next : Nat := 0
  owner : Nat := 0
  value : Int := 0

structure InsertionHeader where
  length : Nat
  node : Nat → InsertionNode

structure InsertionResult where
  returned : Nat
  header : InsertionHeader

private def update (nodes : Nat → InsertionNode) (id : Nat)
    (value : InsertionNode) : Nat → InsertionNode :=
  fun key => if key == id then value else nodes key

/-- Pointer tokens use zero for nil, one for the sentinel, and distinct
tokens for elements. The receiver list owner has token one.
Go 1.27.0, src/container/list/list.go:92–100. -/
def insertNode (header : InsertionHeader) (element after : Nat) : InsertionResult :=
  let p := update header.node element { header.node element with prev := after }
  let q := update p element { p element with next := (p after).next }
  let r := update q (q element).prev { q (q element).prev with next := element }
  let s := update r (r element).next { r (r element).next with prev := element }
  let t := update s element { s element with owner := 1 }
  ⟨element, ⟨header.length + 1, t⟩⟩

/-- The caller supplies the identity of the newly allocated element.
Go 1.27.0, src/container/list/list.go:103–105. -/
def insertValue (header : InsertionHeader) (fresh after : Nat) (value : Int) :
    InsertionResult :=
  insertNode { header with node := update header.node fresh { value := value } } fresh after

/-- Go 1.27.0, src/container/list/list.go:85–89,144–147. -/
def pushFront (header : Option InsertionHeader) (fresh : Nat) (value : Int) :
    Option InsertionResult :=
  header.map fun h =>
    let initialized :=
      if (h.node 1).next == 0 then
        ⟨0, update h.node 1 { h.node 1 with prev := 1, next := 1 }⟩
      else h
    insertValue initialized fresh 1 value

/-- A nonzero mark identifies an element in the given node lookup. A mark
with owner other than one is foreign or detached.
Go 1.27.0, src/container/list/list.go:158–165. -/
def insertBefore (header : InsertionHeader) (fresh mark : Nat) (value : Int) :
    Option InsertionResult :=
  if mark == 0 then none
  else if (header.node mark).owner == 1 then
    some (insertValue header fresh (header.node mark).prev value)
  else some ⟨0, header⟩

/-- Go 1.27.0, src/container/list/list.go:169–175. -/
def insertAfter (header : InsertionHeader) (fresh mark : Nat) (value : Int) :
    Option InsertionResult :=
  if mark == 0 then none
  else if (header.node mark).owner == 1 then
    some (insertValue header fresh mark value)
  else some ⟨0, header⟩

theorem insertNode_splice (header : InsertionHeader) (element after : Nat)
    (fresh : element ≠ after) (nextFresh : element ≠ (header.node after).next) :
    let successor := (header.node after).next
    let result := insertNode header element after
    result.returned = element ∧ result.header.length = header.length + 1 ∧
      result.header.node element = ⟨after, successor, 1, (header.node element).value⟩ ∧
      (result.header.node after).next = element ∧
      (result.header.node successor).prev = element := by
  dsimp only
  by_cases same : after = (header.node after).next
  · simp [insertNode, update, fresh, Ne.symm fresh, ← same]
  · simp [insertNode, update, fresh, Ne.symm fresh, nextFresh, Ne.symm nextFresh,
      same, Ne.symm same]

theorem insertValue_splice (header : InsertionHeader) (fresh after : Nat) (value : Int)
    (freshAnchor : fresh ≠ after) (freshNext : fresh ≠ (header.node after).next) :
    let successor := (header.node after).next
    let result := insertValue header fresh after value
    result.returned = fresh ∧ result.header.length = header.length + 1 ∧
      result.header.node fresh = ⟨after, successor, 1, value⟩ ∧
      (result.header.node after).next = fresh ∧
      (result.header.node successor).prev = fresh := by
  simpa [insertValue, update, Ne.symm freshAnchor] using
    (insertNode_splice
      { header with node := update header.node fresh { value := value } }
      fresh after freshAnchor (by simpa [update, Ne.symm freshAnchor] using freshNext))

theorem pushFront_nil (fresh : Nat) (value : Int) :
    pushFront none fresh value = none := rfl

theorem pushFront_zero (header : InsertionHeader) (fresh : Nat) (value : Int)
    (uninitialized : (header.node 1).next = 0) :
    pushFront (some header) fresh value =
      some (insertValue ⟨0, update header.node 1 { header.node 1 with prev := 1, next := 1 }⟩
        fresh 1 value) := by
  simp [pushFront, uninitialized]

theorem pushFront_linked (header : InsertionHeader) (fresh : Nat) (value : Int)
    (initialized : (header.node 1).next ≠ 0) :
    pushFront (some header) fresh value = some (insertValue header fresh 1 value) := by
  simp [pushFront, initialized]

theorem insertBefore_nilMark (header : InsertionHeader) (fresh : Nat) (value : Int) :
    insertBefore header fresh 0 value = none := rfl

theorem insertBefore_foreign (header : InsertionHeader) (fresh mark : Nat) (value : Int)
    (present : mark ≠ 0) (foreign : (header.node mark).owner ≠ 1) :
    insertBefore header fresh mark value = some ⟨0, header⟩ := by
  simp [insertBefore, present, foreign]

theorem insertBefore_owned (header : InsertionHeader) (fresh mark : Nat) (value : Int)
    (present : mark ≠ 0) (owned : (header.node mark).owner = 1) :
    insertBefore header fresh mark value =
      some (insertValue header fresh (header.node mark).prev value) := by
  simp [insertBefore, present, owned]

theorem insertAfter_nilMark (header : InsertionHeader) (fresh : Nat) (value : Int) :
    insertAfter header fresh 0 value = none := rfl

theorem insertAfter_foreign (header : InsertionHeader) (fresh mark : Nat) (value : Int)
    (present : mark ≠ 0) (foreign : (header.node mark).owner ≠ 1) :
    insertAfter header fresh mark value = some ⟨0, header⟩ := by
  simp [insertAfter, present, foreign]

theorem insertAfter_owned (header : InsertionHeader) (fresh mark : Nat) (value : Int)
    (present : mark ≠ 0) (owned : (header.node mark).owner = 1) :
    insertAfter header fresh mark value = some (insertValue header fresh mark value) := by
  simp [insertAfter, present, owned]

end GoLean.Container.LinkedList
