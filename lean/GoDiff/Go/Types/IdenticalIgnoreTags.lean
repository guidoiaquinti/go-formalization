import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.IdenticalIgnoreTags

open GoLean.Go.Types.IdenticalIgnoreTags

private def field (name : Nat) (tag : Int) (ty : Tree) : Tree :=
  .node 2 name tag.toNat [ty]

private def fixture (wrapper layout tag : Int) : Tree :=
  let int : Tree := .node 0 1 0 []
  let text : Tree := .node 0 2 0 []
  let intField := field 1 tag int
  let textField := field 2 (tag + 1) text
  let shape : Tree := .node 1 0 0 (match layout with
    | 1 => [textField, intField]
    | 2 => [intField, field 3 (tag + 1) text]
    | 3 => [intField, field 4 (tag + 1) text]
    | 4 => [field 5 tag int, textField]
    | 5 => [intField, field 2 (tag + 1) int]
    | 6 => [intField]
    | _ => [intField, textField])
  match wrapper with
  | 1 => .node 3 0 0 [shape]
  | 2 => .node 4 0 0 [shape]
  | 3 => .node 5 1 0 [shape]
  | 4 => .node 5 2 0 [shape]
  | 5 => .node 6 0 0 [text, .node 3 0 0 [shape]]
  | 6 | 8 => .node 7 0 0 [shape]
  | _ => shape

def main : IO Unit := runTuple fun row => do
  let [w, l, tag, w', l', tag'] := row | throw (IO.userError "expected two type fixtures")
  let left := fixture w l tag
  let right := fixture w' l' tag'
  return s!"{identical left right} {identicalIgnoreTags left right}"
