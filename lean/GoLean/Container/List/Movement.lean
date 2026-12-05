import GoLean.Container.List.Insertion

namespace GoLean.Container.LinkedList

private def alter (nodes : Nat → InsertionNode) (id : Nat)
    (change : InsertionNode → InsertionNode) : Nat → InsertionNode :=
  fun key => if key == id then change (nodes key) else nodes key

private def unlink (nodes : Nat → InsertionNode) (element : Nat) : Nat → InsertionNode :=
  let p := alter nodes (nodes element).prev (fun n => { n with next := (nodes element).next })
  alter p (p element).next (fun n => { n with prev := (p element).prev })

/-- Go 1.27.0 src/container/list/list.go:118–129. An explicit node store
preserves the write order, including reading the anchor's link after unlinking. -/
def moveNode (h : InsertionHeader) (element anchor : Nat) : InsertionHeader :=
  if element == anchor then h
  else
    let detached := unlink h.node element
    let p := alter detached element (fun n => { n with prev := anchor })
    let q := alter p element (fun n => { n with next := (p anchor).next })
    let r := alter q (q element).prev (fun n => { n with next := element })
    let s := alter r (r element).next (fun n => { n with prev := element })
    { h with node := s }

def moveToFront (h : InsertionHeader) (e : Nat) : Option InsertionHeader :=
  if e == 0 then none
  else if (h.node e).owner != 1 || (h.node 1).next == e then some h
  else some (moveNode h e 1)

def moveToBack (h : InsertionHeader) (e : Nat) : Option InsertionHeader :=
  if e == 0 then none
  else if (h.node e).owner != 1 || (h.node 1).prev == e then some h
  else some (moveNode h e (h.node 1).prev)

/-- Go 1.27.0 src/container/list/list.go:180–219. A nil mark is inspected
only after passing the receiver ownership and equal-identity guards. -/
def moveBefore (h : InsertionHeader) (e mark : Nat) : Option InsertionHeader :=
  if e == 0 then none
  else if (h.node e).owner != 1 || e == mark then some h
  else if mark == 0 then none
  else if (h.node mark).owner != 1 then some h
  else some (moveNode h e (h.node mark).prev)

def moveAfter (h : InsertionHeader) (e mark : Nat) : Option InsertionHeader :=
  if e == 0 then none
  else if (h.node e).owner != 1 || e == mark then some h
  else if mark == 0 then none
  else if (h.node mark).owner != 1 then some h
  else some (moveNode h e mark)

/-- Go 1.27.0 src/container/list/list.go:108–115. The detached element keeps
its payload and loses both links and its owner. -/
def removeNode (h : InsertionHeader) (e : Nat) : InsertionHeader :=
  ⟨h.length - 1, alter (unlink h.node e) e (fun n => { n with next := 0, prev := 0, owner := 0 })⟩

/-- Go 1.27.0 src/container/list/list.go:134–141. -/
def remove (h : InsertionHeader) (e : Nat) : Option (Int × InsertionHeader) :=
  if e == 0 then none
  else if (h.node e).owner == 1 then some ((h.node e).value, removeNode h e)
  else some ((h.node e).value, h)

private def bypassNext (nodes : Nat → InsertionNode) (e key : Nat) : Nat :=
  if key = (nodes e).prev then (nodes e).next else (nodes key).next

private def bypassPrev (nodes : Nat → InsertionNode) (e key : Nat) : Nat :=
  if key = (nodes e).next then (nodes e).prev else (nodes key).prev

private theorem unlink_fields (nodes : Nat → InsertionNode) (e key : Nat) :
    unlink nodes e key =
      { nodes key with next := bypassNext nodes e key, prev := bypassPrev nodes e key } := by
  have next : (alter nodes (nodes e).prev (fun n => { n with next := (nodes e).next }) e).next =
      (nodes e).next := by
    simp only [alter, beq_iff_eq]
    split <;> rfl
  have prev : (alter nodes (nodes e).prev (fun n => { n with next := (nodes e).next }) e).prev =
      (nodes e).prev := by
    simp only [alter, beq_iff_eq]
    split <;> rfl
  unfold unlink
  dsimp only
  rw [next, prev]
  simp only [alter, beq_iff_eq, bypassNext, bypassPrev]
  by_cases hn : key = (nodes e).next
  · simp only [ite_eq_left hn]
    by_cases hp : key = (nodes e).prev
    · simp only [ite_eq_left hp]
    · simp only [ite_eq_right hp]
  · simp only [ite_eq_right hn]
    by_cases hp : key = (nodes e).prev
    · simp only [ite_eq_left hp]
    · simp only [ite_eq_right hp]

/-- Every changed pointer is specified, including overlapping old and new
    neighbors. The next node of the anchor is read after the bypass. -/
theorem moveNode_fields (h : InsertionHeader) (e anchor key : Nat) (different : e ≠ anchor) :
    let following := bypassNext h.node e anchor
    (moveNode h e anchor).node key =
      { h.node key with
        next := if key = anchor then e else if key = e then following else bypassNext h.node e key
        prev := if key = following then e else if key = e then anchor else bypassPrev h.node e key } := by
  simp only [moveNode, beq_iff_eq, ite_eq_right different]
  simp only [alter, beq_iff_eq, ite_eq_right different.symm,
    unlink_fields]
  by_cases ha : key = anchor <;> by_cases he : key = e <;>
    by_cases hf : key = bypassNext h.node e anchor <;> simp_all

theorem removeNode_fields (h : InsertionHeader) (e key : Nat) :
    (removeNode h e).node key =
      if key = e then ⟨0, 0, 0, (h.node key).value⟩
      else { h.node key with next := bypassNext h.node e key, prev := bypassPrev h.node e key } := by
  by_cases same : key = e <;> simp [removeNode, alter, same, unlink_fields]

theorem moveNode_same (h : InsertionHeader) (e : Nat) :
    moveNode h e e = h := by simp [moveNode]

theorem moveNode_length (h : InsertionHeader) (e anchor : Nat) :
    (moveNode h e anchor).length = h.length := by
  by_cases same : e = anchor <;> simp [moveNode, same]

private theorem alter_value (nodes : Nat → InsertionNode) (id key : Nat)
    (change : InsertionNode → InsertionNode) (same : ∀ n, (change n).value = n.value) :
    (alter nodes id change key).value = (nodes key).value := by
  unfold alter
  split <;> simp [same]

private theorem alter_at (nodes : Nat → InsertionNode) (id : Nat)
    (change : InsertionNode → InsertionNode) :
    alter nodes id change id = change (nodes id) := by simp [alter]

private theorem alter_next (nodes : Nat → InsertionNode) (id key : Nat)
    (change : InsertionNode → InsertionNode) (same : ∀ n, (change n).next = n.next) :
    (alter nodes id change key).next = (nodes key).next := by
  unfold alter
  split <;> simp [same]

private theorem alter_prev (nodes : Nat → InsertionNode) (id key : Nat)
    (change : InsertionNode → InsertionNode) (same : ∀ n, (change n).prev = n.prev) :
    (alter nodes id change key).prev = (nodes key).prev := by
  unfold alter
  split <;> simp [same]

theorem moveNode_anchorLinks (h : InsertionHeader) (e anchor : Nat) (different : e ≠ anchor) :
    ((moveNode h e anchor).node anchor).next = e := by
  simp [moveNode, different, alter_at, alter_next, alter_prev]

theorem moveNode_preservesPayload (h : InsertionHeader) (e anchor key : Nat) :
    ((moveNode h e anchor).node key).value = (h.node key).value := by
  by_cases same : e = anchor
  · simp [moveNode, same]
  · simp [moveNode, same, unlink, alter_value]

theorem moveToFront_result (h : InsertionHeader) (e : Nat) :
    moveToFront h e = if e = 0 then none
      else if (h.node e).owner = 1 ∧ (h.node 1).next ≠ e then some (moveNode h e 1)
      else some h := by
  by_cases present : e = 0 <;> by_cases owned : (h.node e).owner = 1 <;>
    by_cases first : (h.node 1).next = e <;> simp [moveToFront, present, owned, first]

theorem moveToBack_result (h : InsertionHeader) (e : Nat) :
    moveToBack h e = if e = 0 then none
      else if (h.node e).owner = 1 ∧ (h.node 1).prev ≠ e then some (moveNode h e (h.node 1).prev)
      else some h := by
  by_cases present : e = 0 <;> by_cases owned : (h.node e).owner = 1 <;>
    by_cases last : (h.node 1).prev = e <;> simp [moveToBack, present, owned, last]

theorem moveBefore_result (h : InsertionHeader) (e mark : Nat) :
    moveBefore h e mark =
      if e = 0 ∨ ((h.node e).owner = 1 ∧ e ≠ mark ∧ mark = 0) then none
      else if (h.node e).owner = 1 ∧ e ≠ mark ∧ (h.node mark).owner = 1 then
        some (moveNode h e (h.node mark).prev)
      else some h := by
  by_cases eNil : e = 0 <;> by_cases owned : (h.node e).owner = 1 <;>
    by_cases same : e = mark <;> by_cases markNil : mark = 0 <;>
    by_cases markOwned : (h.node mark).owner = 1 <;>
    simp [moveBefore, eNil, owned, same, markNil, markOwned]

theorem moveAfter_result (h : InsertionHeader) (e mark : Nat) :
    moveAfter h e mark =
      if e = 0 ∨ ((h.node e).owner = 1 ∧ e ≠ mark ∧ mark = 0) then none
      else if (h.node e).owner = 1 ∧ e ≠ mark ∧ (h.node mark).owner = 1 then
        some (moveNode h e mark)
      else some h := by
  by_cases eNil : e = 0 <;> by_cases owned : (h.node e).owner = 1 <;>
    by_cases same : e = mark <;> by_cases markNil : mark = 0 <;>
    by_cases markOwned : (h.node mark).owner = 1 <;>
    simp [moveAfter, eNil, owned, same, markNil, markOwned]

theorem remove_nil (h : InsertionHeader) : remove h 0 = none := rfl

theorem moveToFront_owned (h : InsertionHeader) (e : Nat)
    (present : e ≠ 0) (owned : (h.node e).owner = 1) (notFirst : (h.node 1).next ≠ e) :
    moveToFront h e = some (moveNode h e 1) := by
  simp [moveToFront, present, owned, notFirst]

theorem moveToBack_owned (h : InsertionHeader) (e : Nat)
    (present : e ≠ 0) (owned : (h.node e).owner = 1) (notLast : (h.node 1).prev ≠ e) :
    moveToBack h e = some (moveNode h e (h.node 1).prev) := by
  simp [moveToBack, present, owned, notLast]

theorem moveBefore_owned (h : InsertionHeader) (e mark : Nat)
    (present : e ≠ 0) (markPresent : mark ≠ 0) (different : e ≠ mark)
    (owned : (h.node e).owner = 1) (markOwned : (h.node mark).owner = 1) :
    moveBefore h e mark = some (moveNode h e (h.node mark).prev) := by
  simp [moveBefore, present, markPresent, different, owned, markOwned]

theorem moveAfter_owned (h : InsertionHeader) (e mark : Nat)
    (present : e ≠ 0) (markPresent : mark ≠ 0) (different : e ≠ mark)
    (owned : (h.node e).owner = 1) (markOwned : (h.node mark).owner = 1) :
    moveAfter h e mark = some (moveNode h e mark) := by
  simp [moveAfter, present, markPresent, different, owned, markOwned]

theorem moveBefore_foreign (h : InsertionHeader) (e mark : Nat) (present : e ≠ 0)
    (foreign : (h.node e).owner ≠ 1) : moveBefore h e mark = some h := by
  simp [moveBefore, present, foreign]

theorem moveAfter_foreign (h : InsertionHeader) (e mark : Nat) (present : e ≠ 0)
    (foreign : (h.node e).owner ≠ 1) : moveAfter h e mark = some h := by
  simp [moveAfter, present, foreign]

theorem removeNode_detaches (h : InsertionHeader) (e : Nat) :
    (removeNode h e).length = h.length - 1 ∧
      (removeNode h e).node e = ⟨0, 0, 0, (h.node e).value⟩ := by
  constructor
  · rfl
  · simp [removeNode, alter, unlink]

theorem remove_owned (h : InsertionHeader) (e : Nat)
    (present : e ≠ 0) (owned : (h.node e).owner = 1) :
    remove h e = some ((h.node e).value, removeNode h e) := by
  simp [remove, present, owned]

theorem remove_foreign (h : InsertionHeader) (e : Nat) (present : e ≠ 0)
    (foreign : (h.node e).owner ≠ 1) : remove h e = some ((h.node e).value, h) := by
  simp [remove, present, foreign]

end GoLean.Container.LinkedList
