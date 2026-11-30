namespace GoLean.Runtime.SpanList

-- Go 1.27.0 src/runtime/mheap.go:1833–1933. Zero is the nil identity.
structure Head where
  first : Nat := 0
  last : Nat := 0
  deriving Inhabited

structure Link where
  next : Nat := 0
  prev : Nat := 0
  owner : Nat := 0
  deriving Inhabited

structure Lists where
  heads : Array Head
  links : Array Link

def getHead (s : Lists) (list : Nat) : Head := s.heads[list]?.getD default

def getLink (s : Lists) (span : Nat) : Link := s.links[span]?.getD default

private def putHead (s : Lists) (list : Nat) (head : Head) : Lists :=
  { s with heads := s.heads.setIfInBounds list head }

private def putLink (s : Lists) (span : Nat) (link : Link) : Lists :=
  { s with links := s.links.setIfInBounds span link }

def inList (s : Lists) (span : Nat) : Bool :=
  (getLink s span).owner != 0

def initList (s : Lists) (list : Nat) : Lists :=
  putHead s list {}

def isEmpty (s : Lists) (list : Nat) : Bool :=
  (getHead s list).first == 0

private def isDetached (node : Link) : Bool :=
  node.next == 0 && node.prev == 0 && node.owner == 0

def remove (s : Lists) (list span : Nat) : Option Lists := do
  let node := getLink s span
  if node.owner != list then none else
    let head := getHead s list
    let s := if head.first == span then s
      else putLink s node.prev { getLink s node.prev with next := node.next }
    let s := if head.last == span then s
      else putLink s node.next { getLink s node.next with prev := node.prev }
    let first := if head.first == span then node.next else head.first
    let last := if head.last == span then node.prev else head.last
    some (putLink (putHead s list ⟨first,last⟩) span {})

def insert (s : Lists) (list span : Nat) : Option Lists := do
  if !isDetached (getLink s span) then none else
    let head := getHead s list
    let s := putLink s span ⟨head.first, 0, list⟩
    if head.first == 0 then some (putHead s list ⟨span,span⟩)
    else
      let s := putLink s head.first { getLink s head.first with prev := span }
      some (putHead s list ⟨span,head.last⟩)

def insertBack (s : Lists) (list span : Nat) : Option Lists := do
  if !isDetached (getLink s span) then none else
    let head := getHead s list
    let s := putLink s span ⟨0, head.last, list⟩
    if head.last == 0 then some (putHead s list ⟨span,span⟩)
    else
      let s := putLink s head.last { getLink s head.last with next := span }
      some (putHead s list ⟨head.first,span⟩)

private def reparent (list : Nat) : Nat → Nat → Lists → Lists
  | 0, _, s => s
  | fuel + 1, span, s =>
    if span == 0 then s
    else
      let node := getLink s span
      reparent list fuel node.next (putLink s span { node with owner := list })

def takeAll (s : Lists) (list other : Nat) : Lists :=
  if isEmpty s other then s
  else
    let src := getHead s other
    let dst := getHead s list
    let s := reparent list s.links.size src.first s
    let s := if dst.first == 0 then putHead s list src
      else
        let s := putLink s src.last { getLink s src.last with next := dst.first }
        let s := putLink s dst.first { getLink s dst.first with prev := src.last }
        putHead s list ⟨src.first,dst.last⟩
    initList s other

theorem inList_owner (s : Lists) (span : Nat) :
    inList s span = ((getLink s span).owner != 0) := rfl

theorem initList_keepsLinks (s : Lists) (list : Nat) :
    (initList s list).links = s.links := rfl

theorem isEmpty_first (s : Lists) (list : Nat) :
    isEmpty s list = ((getHead s list).first == 0) := rfl

theorem remove_wrongOwner (s : Lists) (list span : Nat)
    (wrong : (getLink s span).owner != list) : remove s list span = none := by
  simp [remove, wrong]

theorem insert_linked (s : Lists) (list span : Nat)
    (linked : isDetached (getLink s span) = false) : insert s list span = none := by
  simp [insert, linked]

theorem insertBack_linked (s : Lists) (list span : Nat)
    (linked : isDetached (getLink s span) = false) : insertBack s list span = none := by
  simp [insertBack, linked]

theorem takeAll_empty (s : Lists) (list other : Nat)
    (empty : isEmpty s other) : takeAll s list other = s := by
  simp [takeAll, empty]

end GoLean.Runtime.SpanList
