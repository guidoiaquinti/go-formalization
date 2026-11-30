import GoLean.Regexp.Syntax.ParserLeading
import GoDiff.Math.Bits.Tuple

open GoLean.Regexp.Syntax.ParserLeading
open GoLean.Regexp.Syntax.TreeMetadata (Node)

private def nums (n : List Int) : String := String.intercalate "," (n.map toString)

private def bit (b : Bool) : Nat := if b then 1 else 0

private def state (s : Parser) (out : Nat) : String :=
  let objects := s.nodes.toList.drop 1 |>.map fun e =>
    let n := e.node
    s!"{n.op},{n.flags},{n.minimum},{n.maximum},{n.capture},{e.freeNext},{bit e.heightCached},{bit e.sizeCached},{n.name.length}/{nums n.runes}/{nums n.children}"
  s!"{out},{s.free},{s.allocations};" ++ String.intercalate ":" objects

private def node (id op flags : Nat) (runes children : List Int) : Entry :=
  { node := ⟨op, flags, runes, children, -Int.ofNat id, id, id, [65]⟩,
    heightCached := true, sizeCached := true }

private def graph (depth fan leafOp flags length free : Nat) : Parser × Nat :=
  let runes := [-1, 65, 107, 0xfffd, 0x1f600].take length
  let nodes := #[default, node 1 leafOp flags runes [], node 2 3 0 [97] [],
    node 3 6 0 [] [], { node 4 13 2 [] [2] with freeNext := 5 }, node 5 17 4 [] [3]]
  let (result, root) := (List.range depth).foldl (fun (nodes, root) i =>
    let children := Int.ofNat root :: ([2,3].take (fan - 1))
    (nodes.push (node (6+i) 18 ((flags+i)%65536) [] children), 6+i)) (nodes, 1)
  (⟨result, if free == 0 then 0 else 4, result.size - 1⟩, root)

def main : IO Unit := runTuple fun row => do
  let depth :: fan :: leafOp :: flags :: length :: cut :: recycle :: free :: op :: bytes :=
    row.map Int.toNat | throw (IO.userError "expected parser leading row")
  let (s, root) := graph depth fan leafOp flags length free
  let (allocated, obj) := newRegexp s op
  let recycled := reuse s root
  let (text, caseFlag) := leadingString s root
  let first := leadingRegexp s root
  let (trimmedText, afterText) := removeLeadingString s root cut
  let (trimmed, after) := removeLeadingRegexp s root (recycle != 0)
  let parsed := literalRegexp bytes flags
  let inline := if parsed.runes.length ≤ 2 then 1 else 0
  let head := (parsed.runes ++ [0,0]).take 2
  return String.intercalate "|" [state allocated obj, state recycled root, s!"{nums text}/{caseFlag}/{first}",
    state trimmedText afterText, state trimmed after, s!"{parsed.op},{parsed.flags},{inline}/{nums parsed.runes}/{nums head}"]
