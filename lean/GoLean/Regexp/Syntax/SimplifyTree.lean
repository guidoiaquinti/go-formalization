import GoLean.Regexp.Syntax.TreeMetadata

namespace GoLean.Regexp.Syntax.SimplifyTree

open TreeMetadata (Node)

abbrev Arena := Array Node

structure Tree where
  nodes : Arena
  root : Int := -1

private def appendNode (nodes : Arena) (node : Node) : Tree :=
  ⟨nodes.push node, Int.ofNat nodes.size⟩

private def lookup (nodes : Arena) (root : Int) : Option Node :=
  if root < 0 then none else nodes[root.toNat]?

/-- Go 1.27.0 regexp/syntax/simplify.go:134–151. Node indices preserve
pointer tests, including the optional reuse of the original unary node. -/
def simplify1 (nodes : Arena) (op flags : Nat) (child original : Int) : Except String Tree := do
  let some sub := lookup nodes child | throw "nil pointer"
  let greedy := flags.testBit 5
  if sub.op == 2 || sub.op == op && sub.flags.testBit 5 == greedy then return ⟨nodes, child⟩
  if let some previous := lookup nodes original then
    if previous.op == op && previous.flags.testBit 5 == greedy then
      match previous.children with
      | [] => throw "bounds"
      | head :: _ => if head == child then return ⟨nodes, original⟩
  return appendNode nodes { op, flags, children := [child] }

private def makeConcat (nodes : Arena) (children : List Int) : Tree :=
  appendNode nodes { op := 18, children }

private def extendSuffix (flags : Nat) (child : Int) : Nat → Tree → Except String Tree
  | 0, suffix => .ok suffix
  | count + 1, suffix => do
    let next := makeConcat suffix.nodes [child, suffix.root]
    let optional ← simplify1 next.nodes 16 flags next.root (-1)
    extendSuffix flags child count optional

private def repeatTree (node : Node) (child : Tree) : Except String Tree := do
  let low := node.minimum
  let high := node.maximum
  if high == -1 then
    if low == 0 then simplify1 child.nodes 14 node.flags child.root (-1)
    else if low == 1 then simplify1 child.nodes 15 node.flags child.root (-1)
    else
      let last ← simplify1 child.nodes 15 node.flags child.root (-1)
      return makeConcat last.nodes (List.replicate ((low - 1).toNat) child.root ++ [last.root])
  else if low == 1 && high == 1 then return child
  else
    let required := List.replicate low.toNat child.root
    if high > low then
      let last ← simplify1 child.nodes 16 node.flags child.root (-1)
      let suffix ← extendSuffix node.flags child.root (high - low - 1).toNat last
      if required.isEmpty then return suffix
      else return makeConcat suffix.nodes (required ++ [suffix.root])
    else if required.isEmpty then return appendNode child.nodes { op := 1 }
    else return makeConcat child.nodes required

private def simplifyAt : Nat → Arena → Int → Except String Tree
  | 0, _, _ => .error "nonterminating walk"
  | fuel + 1, nodes, root => do
    let some node := lookup nodes root | return ⟨nodes, -1⟩
    match node.op with
    | 13 | 18 | 19 =>
      let (state, children) ← node.children.foldlM (fun (state, rev) child => do
        let simplified ← simplifyAt fuel state child
        return (simplified.nodes, simplified.root :: rev)) (nodes, [])
      let children := children.reverse
      if children == node.children then return ⟨state, root⟩
      else return appendNode state { node with children, runes := [] }
    | 14 | 15 | 16 =>
      let some first := node.children.head? | throw "bounds"
      let child ← simplifyAt fuel nodes first
      simplify1 child.nodes node.op node.flags child.root root
    | 17 =>
      if node.minimum == 0 && node.maximum == 0 then return appendNode nodes { op := 2 }
      let some first := node.children.head? | throw "bounds"
      let child ← simplifyAt fuel nodes first
      repeatTree node child
    | _ => return ⟨nodes, root⟩

/-- Go 1.27.0 regexp/syntax/simplify.go:14–121. The arena makes shared or
reused children distinguishable from structurally equal copies. -/
def simplify (nodes : Arena) (root : Int) : Except String Tree :=
  simplifyAt (nodes.size + 1) nodes root

theorem simplify_nil (nodes : Arena) : simplify nodes (-1) = .ok ⟨nodes, -1⟩ := rfl

theorem simplify1_empty (nodes : Arena) (op flags : Nat) (child original : Int)
    (sub : Node) (present : lookup nodes child = some sub) (empty : sub.op = 2) :
    simplify1 nodes op flags child original = .ok ⟨nodes, child⟩ := by
  simp [simplify1, present, empty]
  rfl

end GoLean.Regexp.Syntax.SimplifyTree
