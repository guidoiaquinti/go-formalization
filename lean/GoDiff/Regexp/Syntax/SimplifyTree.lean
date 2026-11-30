import GoLean.Regexp.Syntax.SimplifyTree
import GoDiff.Math.Bits.Tuple

open GoLean.Regexp.Syntax.SimplifyTree
open GoLean.Regexp.Syntax.TreeMetadata (Node)

private def csv (row : List Int) : String :=
  String.intercalate "," (row.map toString)

private def decodeNodes : Nat → List Int → Arena → Option Arena
  | 0, [], result => some result
  | fuel + 1, op :: flags :: low :: high :: cap :: nr :: nc :: rest, result =>
    let runes := rest.take nr.toNat
    let children := (rest.drop nr.toNat).take nc.toNat
    decodeNodes fuel (rest.drop (nr.toNat + nc.toNat))
      (result.push ⟨op.toNat, flags.toNat, runes, children, low, high, cap, [120]⟩)
  | _, _, _ => none

private def fields (node : Node) : String :=
  s!"{node.op},{node.flags},{node.minimum},{node.maximum},{node.capture}:{csv node.runes}:" ++
    String.intercalate "," (node.name.map toString)

private def render (nodes : Arena) (initial : Nat) : Nat → Int → List Int → String × List Int
  | 0, _, seen => ("depth", seen)
  | fuel + 1, root, seen =>
    if root < 0 then ("-", seen)
    else if let some node := nodes[root.toNat]? then
      let (name, seen, fresh) :=
        if root.toNat < initial then ("o" ++ toString root, seen, !(seen.contains root))
        else
          let n := seen.filter (fun idx => initial ≤ idx.toNat)
          match n.idxOf? root with
          | some i => ("n" ++ toString i, seen, false)
          | none => ("n" ++ toString n.length, seen, true)
      if !fresh then (name, seen)
      else
        let (out, visited) := node.children.foldl (fun (words, visited) child =>
          let (word, next) := render nodes initial fuel child visited
          (word :: words, next)) ([], seen ++ [root])
        (s!"{name}={fields node}[{String.intercalate ";" out.reverse}]", visited)
    else ("missing", seen)

private def treeWire (initial : Nat) : Except String Tree → String
  | .error reason => s!"panic:{reason}"
  | .ok tree => (render tree.nodes initial (tree.nodes.size + 1) tree.root []).1

def main : IO Unit := runTuple fun row => do
  let root :: operation :: flags :: child :: original :: count :: rest := row
    | throw (IO.userError "expected regexp simplification fixture")
  let some nodes := decodeNodes count.toNat rest #[] | throw (IO.userError "invalid simplification node table")
  return treeWire nodes.size (simplify nodes root) ++ "|" ++
    treeWire nodes.size (simplify1 nodes operation.toNat flags.toNat child original)
