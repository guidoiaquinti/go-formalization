namespace GoLean.Unique

structure StoredKey where
  identity : Nat
  key : Option Int
  hash : Nat
  deriving Inhabited

inductive InsertTree where
  | leaf (chain : List StoredKey)
  | branch (children : List (Nat × InsertTree))

private def slot (hash level : Nat) : Nat := (hash >>> (4*level)) % 16

private def distinctBranches (old : List StoredKey) (oldHash : Nat) (new : StoredKey) :
    Nat → Option InsertTree
  | 0 => none
  | level+1 =>
    let a := slot oldHash level
    let b := slot new.hash level
    if a == b then (distinctBranches old oldHash new level).map (fun child => .branch [(a,child)])
    else some (.branch [(a,.leaf old),(b,.leaf [new])])

/-- Go 1.27.0 unique/canonmap.go:145–177. The remaining level counts
nibbles below the occupied slot. None represents exhausted hash bits. -/
def canonExpand (old : List StoredKey) (new : StoredKey) (level : Nat) : Option InsertTree :=
  let oldHash := (old.head?.getD default).hash
  if oldHash == new.hash then some (.leaf (new::old))
  else distinctBranches old oldHash new level

private def replaceChild (children : List (Nat × InsertTree)) (i : Nat) (node : InsertTree) :=
  (i,node) :: children.filter (fun (j,_) => j != i)

/-- Sequential path through Go 1.27.0 unique/canonmap.go:58–137.
Lock validation succeeds because no other operation mutates the tree. -/
def loadOrStore (root : InsertTree) (key : Int) (hash identity : Nat) :
    Nat → Option (Nat × InsertTree)
  | 0 => none
  | level+1 => do
    let .branch children := root | none
    let i := slot hash level
    let new : StoredKey := ⟨identity,some key,hash⟩
    match children.find? (fun (j,_) => i == j) with
    | none => return (identity,.branch (replaceChild children i (.leaf [new])))
    | some (_, .branch inner) =>
      let (id,subtree) ← loadOrStore (.branch inner) key hash identity level
      return (id,.branch (replaceChild children i subtree))
    | some (_, .leaf chain) =>
      match chain.find? (fun e => e.key == some key) with
      | some e => return (e.identity,root)
      | none =>
        let surviving := chain.filter (fun e => e.key.isSome)
        let child ← if surviving.isEmpty then some (.leaf [new]) else canonExpand surviving new level
        return (identity,.branch (replaceChild children i child))

theorem canonExpand_collision (a b : StoredKey) (rest : List StoredKey) (n : Nat)
    (same : a.hash = b.hash) :
    canonExpand (a::rest) b n = some (.leaf (b::a::rest)) := by simp [canonExpand,same]

theorem loadOrStore_empty (key : Int) (hash id : Nat) :
    (loadOrStore (.branch []) key hash id 16).map Prod.fst = some id := rfl

end GoLean.Unique
