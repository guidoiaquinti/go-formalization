import Init

namespace GoLean.Regexp.Syntax.TreeMetadata

structure Node where
  op : Nat
  flags : Nat := 0
  runes : List Int := []
  children : List Int := []
  minimum : Int := 0
  maximum : Int := 0
  capture : Int := 0
  name : List Nat := []
deriving Inhabited

private def lookupNode (nodes : Array Node) (index : Int) : Option Node :=
  if index < 0 then none else nodes[index.toNat]?

private def equality (nodes : Array Node) : Nat → Int → Int → Except String Bool
  | 0, _, _ => .error "nonterminating walk"
  | fuel + 1, x, y =>
    match lookupNode nodes x, lookupNode nodes y with
    | none, none => .ok true
    | none, some _ | some _, none => .ok false
    | some x, some y =>
      if x.op != y.op then .ok false
      else
        let sameFlag := fun bit => x.flags.testBit bit == y.flags.testBit bit
        let equalFirstChild := fun _ =>
          match x.children.head?, y.children.head? with
          | some a, some b => equality nodes fuel a b
          | _, _ => .error "bounds"
        match x.op with
        | 10 => .ok (sameFlag 8)
        | 3 | 4 => .ok (sameFlag 0 && x.runes == y.runes)
        | 18 | 19 =>
          if x.children.length != y.children.length then .ok false
          else (x.children.zip y.children).allM fun (a,b) => equality nodes fuel a b
        | 14 | 15 | 16 => if sameFlag 5 then equalFirstChild () else .ok false
        | 17 =>
          if sameFlag 5 && x.minimum == y.minimum && x.maximum == y.maximum
          then equalFirstChild () else .ok false
        | 13 =>
          if x.capture == y.capture && x.name == y.name then equalFirstChild () else .ok false
        | _ => .ok true

def regexpEqual (nodes : Array Node) (x y : Int) : Except String Bool :=
  equality nodes (nodes.size + 1) x y

private def maximumCapture (nodes : Array Node) : Nat → Int → Except String Int
  | 0, _ => .error "nonterminating walk"
  | fuel + 1, index =>
    match lookupNode nodes index with
    | none => .error "nil receiver"
    | some node =>
      node.children.foldlM (fun largest child => do
        let next ← maximumCapture nodes fuel child
        return max largest next) (if node.op == 13 then node.capture else 0)

def maxCap (nodes : Array Node) (index : Int) : Except String Int :=
  maximumCapture nodes (nodes.size + 1) index

structure NamesResult where
  names : Array (List Nat)
  error : String := ""

private def walkNames (nodes : Array Node) : Nat → Int → Array (List Nat) → NamesResult
  | 0, _, names => ⟨names, "nonterminating walk"⟩
  | fuel + 1, index, names =>
    match lookupNode nodes index with
    | none => ⟨names, "nil receiver"⟩
    | some node =>
      let result : NamesResult :=
        if node.op != 13 then ⟨names, ""⟩
        else if node.capture < 0 || node.capture.toNat >= names.size then ⟨names, "bounds"⟩
        else ⟨names.set! node.capture.toNat node.name, ""⟩
      node.children.foldl (fun current child =>
        if current.error != "" then current else walkNames nodes fuel child current.names) result

def fillCapNames (nodes : Array Node) (index : Int) (initial : Array (List Nat)) : NamesResult :=
  walkNames nodes (nodes.size + 1) index initial

def capNames (nodes : Array Node) (index : Int) : Except String (Array (List Nat)) := do
  let largest ← maxCap nodes index
  if largest < -1 then .error "negative length"
  else
    let result := fillCapNames nodes index (Array.replicate (largest + 1).toNat [])
    if result.error != "" then .error result.error else .ok result.names

theorem regexpEqual_nil : regexpEqual #[] (-1) (-1) = .ok true := rfl

theorem maxCap_empty : maxCap #[⟨2,0,[],[],0,0,0,[]⟩] 0 = .ok 0 := rfl

theorem capNames_empty : capNames #[⟨2,0,[],[],0,0,0,[]⟩] 0 = .ok #[[]] := rfl

theorem fillCapNames_outOfBounds :
    (fillCapNames #[⟨13,0,[],[],0,0,3,[97]⟩] 0 #[]).error = "bounds" := by decide

end GoLean.Regexp.Syntax.TreeMetadata
