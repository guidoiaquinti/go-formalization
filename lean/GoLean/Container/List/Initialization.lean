import GoLean.Container.List.Operations

namespace GoLean.Container.LinkedList

/-- Pointer tokens distinguish nil (zero), the receiver's sentinel, and other
elements. The sentinel owner and payload are observed even in synthetic lists. -/
structure ListHeader where
  next : Nat
  prev : Nat
  length : Int
  owner : Nat
  payload : Nat

/-- Go 1.27.0, src/container/list/list.go:54–59. The receiver identity
is unchanged; an absent receiver represents a panic. -/
def listInit (root : Nat) : Option ListHeader → Option ListHeader
  | none => none
  | some h => some { h with next := root, prev := root, length := 0 }

/-- Go 1.27.0, src/container/list/list.go:85–89. Only the forward
link decides whether Init runs. -/
def listLazyInit (root : Nat) : Option ListHeader → Option ListHeader
  | none => none
  | some h => if h.next == 0 then listInit root (some h) else some h

/-- Go 1.27.0, src/container/list/list.go:62. The supplied token is the
sentinel of a newly allocated zero-valued List. -/
def listNew (root : Nat) : Option ListHeader :=
  listInit root (some ⟨0, 0, 0, 0, 0⟩)

/-- Go 1.27.0, src/container/list/list.go:39–44. The neighbor lookup used
by Next also applies to the backward link supplied by Prev. -/
def elementPrev (fields : Option NextFields) : Option Nat := elementNext fields

theorem listInit_nil (root : Nat) : listInit root none = none := rfl

theorem listInit_reset (root : Nat) (h : ListHeader) :
    listInit root (some h) = some ⟨root, root, 0, h.owner, h.payload⟩ := rfl

theorem listLazyInit_nil (root : Nat) : listLazyInit root none = none := rfl

theorem listLazyInit_emptyLink (root prev : Nat) (length : Int) (owner payload : Nat) :
    listLazyInit root (some ⟨0, prev, length, owner, payload⟩) =
      some ⟨root, root, 0, owner, payload⟩ := rfl

theorem listLazyInit_linked (root : Nat) (h : ListHeader) (linked : h.next ≠ 0) :
    listLazyInit root (some h) = some h := by
  simp [listLazyInit, linked]

theorem listNew_empty (root : Nat) :
    listNew root = some ⟨root, root, 0, 0, 0⟩ := rfl

theorem elementPrev_nil : elementPrev none = none := rfl

theorem elementPrev_noOwner (prev : Nat) :
    elementPrev (some ⟨prev, none⟩) = some 0 := rfl

theorem elementPrev_atFront (sentinel : Nat) :
    elementPrev (some ⟨sentinel, some sentinel⟩) = some 0 :=
  elementNext_end sentinel

theorem elementPrev_link (prev sentinel : Nat) (different : prev ≠ sentinel) :
    elementPrev (some ⟨prev, some sentinel⟩) = some prev :=
  elementNext_link prev sentinel different

end GoLean.Container.LinkedList
