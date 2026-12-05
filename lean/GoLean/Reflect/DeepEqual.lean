namespace GoLean.Reflect.DeepEqual

structure Node where
  typ : Nat := 0
  kind : Nat := 0
  identity : Nat := 0
  scalar : Nat := 0
  children : List Nat := []
  entries : List (Nat × Nat) := []
  deriving Inhabited

private def compare (graph : Array Node) :
    Nat → List (Nat × Nat) → Nat → Nat → Bool
  | fuel+1, seen, left, right =>
    let a := graph[left]!
    let b := graph[right]!
    if a.typ != b.typ then false
    else if a.typ = 0 then true
    else if seen.contains (left, right) then true
    else
      let again := compare graph fuel ((left, right) :: seen)
      let sequence := a.children.length == b.children.length &&
        (a.children.zip b.children).all (fun (x, y) => again x y)
      match a.kind with
      | 1 | 2 | 3 =>
        if (a.identity = 0) != (b.identity = 0) then false
        else if a.kind = 3 then
          a.entries.length == b.entries.length &&
          (a.identity == b.identity ||
            a.entries.all fun (k, v) =>
              match b.entries.find? (fun p => p.1 == k) with
              | some (_, w) => again v w
              | none => false)
        else a.children.length == b.children.length &&
          (a.identity == b.identity || sequence)
      | 4 => sequence
      | 5 => a.identity == 0 && b.identity == 0
      | 6 => a.scalar != 0 && a.scalar == b.scalar
      | _ => a.scalar == b.scalar
  | 0, _, _, _ => false

/-- Go 1.27.0 src/reflect/deepequal.go:27–177. Compare a bounded stable
graph. Reference cycles terminate on revisiting a pair along a comparison
path. The graph supplies type identities and comparable map-key tokens. -/
def deepValueEqual (graph : Array Node) (left right : Nat) : Bool :=
  compare graph (graph.size*graph.size+1) [] left right

/-- Go 1.27.0 src/reflect/deepequal.go:229–239. Handle nil and type
mismatches before dispatching to recursive value comparison. -/
def deepEqual (graph : Array Node) (left right : Nat) : Bool :=
  let a := graph[left]!
  let b := graph[right]!
  if a.typ = 0 || b.typ = 0 then a.typ == b.typ
  else if a.typ != b.typ then false
  else deepValueEqual graph left right

theorem deepValueEqual_typeMismatch (graph : Array Node) (left right : Nat)
    (diff : graph[left]!.typ ≠ graph[right]!.typ) :
    deepValueEqual graph left right = false := by simp [deepValueEqual, compare, diff]

theorem deepEqual_nilLeft (graph : Array Node) (left right : Nat)
    (nilLeft : graph[left]!.typ = 0) :
    deepEqual graph left right = (0 == graph[right]!.typ) := by simp [deepEqual, nilLeft]

end GoLean.Reflect.DeepEqual
