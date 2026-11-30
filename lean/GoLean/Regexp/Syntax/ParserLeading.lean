import GoLean.Regexp.Syntax.TreeMetadata
import GoLean.Unicode.Utf8.DecodeRuneInString

namespace GoLean.Regexp.Syntax.ParserLeading

open TreeMetadata (Node)

structure Entry where
  node : Node := ⟨0, 0, [], [], 0, 0, 0, []⟩
  freeNext : Nat := 0
  heightCached : Bool := false
  sizeCached : Bool := false
  deriving Inhabited

structure Parser where
  nodes : Array Entry
  free : Nat
  allocations : Nat

def newRegexp (s : Parser) (op : Nat) : Parser × Nat :=
  let newEntry : Entry := { node := { (default : Entry).node with op } }
  if s.free == 0 then
    ({ s with nodes := s.nodes.push newEntry, allocations := s.allocations + 1 }, s.nodes.size)
  else
    let previous := s.nodes[s.free]!
    let reset := { newEntry with heightCached := previous.heightCached, sizeCached := previous.sizeCached }
    ({ s with nodes := s.nodes.set! s.free reset, free := previous.freeNext }, s.free)

def reuse (s : Parser) (id : Nat) : Parser :=
  let previous := s.nodes[id]!
  let recycled := { previous with freeNext := s.free, heightCached := false }
  { s with nodes := s.nodes.set! id recycled, free := id }

private def nodeAt (s : Parser) (id : Nat) : Node := s.nodes[id]!.node

private def modify (s : Parser) (id : Nat) (fn : Node → Node) : Parser :=
  { s with nodes := s.nodes.modify id fun entry => { entry with node := fn entry.node } }

private def firstChild (node : Node) : Option Nat :=
  if node.op == 18 then node.children.head?.map Int.toNat else none

def leadingString (s : Parser) (id : Nat) : List Int × Nat :=
  let root := nodeAt s id
  let node := (firstChild root).map (nodeAt s) |>.getD root
  if node.op == 3 then (node.runes, node.flags % 2) else ([], 0)

def leadingRegexp (s : Parser) (id : Nat) : Nat :=
  let node := nodeAt s id
  if node.op == 2 then 0
  else match firstChild node with
    | none => id
    | some child => if (nodeAt s child).op == 2 then 0 else child

def removeLeadingRegexp (s : Parser) (id : Nat) (recycle : Bool) : Parser × Nat :=
  let n := nodeAt s id
  match firstChild n with
  | none => newRegexp (if recycle then reuse s id else s) 2
  | some leading =>
    let s := if recycle then reuse s leading else s
    let rest := n.children.drop 1
    let changed := modify s id fun node => { node with children := rest }
    match rest with
    | [] => (modify changed id fun node => { node with op := 2 }, id)
    | [only] => (reuse changed id, only.toNat)
    | _ => (changed, id)

private def removeStringAux : Nat → Parser → Nat → Nat → Parser × Nat
  | 0, s, id, _ => (s, id)
  | fuel + 1, s, id, remove =>
    let n := nodeAt s id
    match firstChild n with
    | some child =>
      let (state, updated) := removeStringAux fuel s child remove
      let children := Int.ofNat updated :: n.children.drop 1
      let state := modify state id fun node => { node with children }
      if (nodeAt state updated).op != 2 then (state, id)
      else
        let state := reuse state updated
        match children.drop 1 with
        | [] => (modify state id fun node => { node with op := 2, children := [] }, id)
        | [only] => (reuse state id, only.toNat)
        | rest => (modify state id fun node => { node with children := rest }, id)
    | none =>
      if n.op != 3 then (s, id)
      else
        let runes := n.runes.drop remove
        (modify s id fun node => { node with runes, op := if runes.isEmpty then 2 else node.op }, id)

def removeLeadingString (s : Parser) (id remove : Nat) : Parser × Nat :=
  removeStringAux s.nodes.size s id remove

private def decode : Nat → List Nat → List Int
  | 0, _ | _, [] => []
  | fuel + 1, bytes =>
    let (rune, size) := GoLean.Unicode.Utf8.decodeRuneInString bytes
    Int.ofNat rune :: decode fuel (bytes.drop size)

def literalRegexp (raw : List Nat) (flags : Nat) : Node :=
  { op := 3, flags, runes := decode raw.length raw }

theorem newRegexp_fresh (s : Parser) (op : Nat) (empty : s.free = 0) :
    (newRegexp s op).2 = s.nodes.size := by simp [newRegexp, empty]

theorem reuse_pushes (s : Parser) (id : Nat) : (reuse s id).free = id := rfl

theorem leadingString_foldBit (s : Parser) (id : Nat) : (leadingString s id).2 < 2 := by
  simp only [leadingString]
  split
  · exact Nat.mod_lt _ (by decide)
  · decide

theorem leadingRegexp_empty (s : Parser) (id : Nat) (empty : (nodeAt s id).op = 2) :
    leadingRegexp s id = 0 := by simp [leadingRegexp, empty]

theorem removeLeadingRegexp_single (s : Parser) (id : Nat) (flag : Bool)
    (none : firstChild (nodeAt s id) = none) :
    removeLeadingRegexp s id flag = newRegexp (if flag then reuse s id else s) 2 := by
  simp [removeLeadingRegexp, none]

theorem removeLeadingString_emptyState (free allocations id n : Nat) :
    removeLeadingString ⟨#[], free, allocations⟩ id n = (⟨#[], free, allocations⟩, id) := rfl

theorem literalRegexp_empty (flags : Nat) : (literalRegexp [] flags).runes = [] := rfl

end GoLean.Regexp.Syntax.ParserLeading
