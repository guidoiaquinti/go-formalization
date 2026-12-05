namespace GoLean.Reflect.VisibleFields

structure Field where
  name : Nat
  descriptor : Nat
  tag : Nat
  package : Nat
  offset : Nat
  anonymous : Bool
  embeddedStruct : Option Nat
  deriving DecidableEq

structure Candidate where
  field : Field
  path : List Nat
  deriving DecidableEq

/-- Follow anonymous struct edges in field index preorder. The active
types are path-local; the same type can contribute on a different path. -/
def walk : Nat → Array (List Field) → Nat → List Nat → List Nat → List Candidate
  | 0, _, _, _, _ => []
  | fuel + 1, nodes, current, active, path =>
    if active.contains current then [] else
      (nodes[current]?.getD []).zipIdx.flatMap fun (field, index) =>
        let next := path ++ [index]
        let nested := match field.embeddedStruct with
          | none => []
          | some child => walk fuel nodes child (current :: active) next
        ⟨field, next⟩ :: nested

def atLeastAsShallow (chosen other : Candidate) : Bool :=
  chosen.field.name == other.field.name && other.path.length <= chosen.path.length

/-- Go 1.27.0, src/reflect/visiblefields.go:16–104. Resolve the name
table by its final observable invariant: only a unique shallowest
occurrence survives. Filtering preserves declaration preorder. -/
def visibleFields (nodes : Array (List Field)) : List Candidate :=
  let candidates := walk nodes.size nodes 0 [] []
  candidates.filter fun c => candidates.countP (atLeastAsShallow c) == 1

theorem visibleFields_candidate (nodes : Array (List Field)) (candidate : Candidate) :
    candidate ∈ visibleFields nodes ↔
      candidate ∈ walk nodes.size nodes 0 [] [] ∧
        (walk nodes.size nodes 0 [] []).countP (atLeastAsShallow candidate) = 1 := by
  simp [visibleFields]

theorem visibleFields_preorder (nodes : Array (List Field)) :
    List.Sublist (visibleFields nodes) (walk nodes.size nodes 0 [] []) := by
  exact List.filter_sublist

private def field (name : Nat) (child : Option Nat := none) : Field :=
  ⟨name, 1, 0, 0, 0, child.isSome, child⟩

theorem visibleFields_equal_depth :
    visibleFields #[[field 1 (some 1), field 2 (some 2)], [field 3], [field 3]] =
      [⟨field 1 (some 1), [0]⟩, ⟨field 2 (some 2), [1]⟩] := by decide

theorem visibleFields_late_override :
    visibleFields #[[field 1 (some 1), field 2 (some 1), field 3], [field 3]] =
      [⟨field 1 (some 1), [0]⟩, ⟨field 2 (some 1), [1]⟩, ⟨field 3, [2]⟩] := by decide

theorem visibleFields_cycle :
    visibleFields #[[field 1 (some 1)], [field 3, field 2 (some 0)]] =
      [⟨field 1 (some 1), [0]⟩, ⟨field 3, [0,0]⟩, ⟨field 2 (some 0), [0,1]⟩] := by decide

theorem visibleFields_shared_embed :
    visibleFields #[[field 1 (some 1), field 2 (some 1)], [field 3]] =
      [⟨field 1 (some 1), [0]⟩, ⟨field 2 (some 1), [1]⟩] := by decide

end GoLean.Reflect.VisibleFields
