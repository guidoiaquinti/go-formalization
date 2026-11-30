import GoLean.Compiler.ABTNodeMetadata
import GoDiff.Math.Bits.Tuple

open GoLean.Compiler.ABTNodeMetadata

private def entries : List Int → List Entry
  | k :: v :: rest => (k,v.toNat) :: entries rest
  | _ => []

private def build (upper : Bool) : Nat → List Entry → NodeView
  | 0, _ => .empty
  | fuel+1, entries =>
    let middle := if upper then entries.length / 2 else (entries.length-1) / 2
    match entries[middle]? with
    | none => .empty
    | some e =>
      let left := build upper fuel (entries.take middle)
      let right := build upper fuel (entries.drop (middle+1))
      .node left right e (max (height left) (height right)+1)

private def wire : Option Entry → String
  | none => "-2147483648:0"
  | some (key, data) => s!"{key}:{data}"

private def summary : NodeView → String
  | .empty => "-"
  | .node l r e h => s!"{wire (some e)}:{h}:{wire (keyAndData l)}:{wire (keyAndData r)}"

def main : IO Unit := runTuple fun row => do
  let key :: upper :: inclusive :: raw := row | throw (IO.userError "expected AVL node metadata")
  let es := entries raw
  let t := build (upper != 0) es.length es
  let fresh := makeNode (max key (-2147483647))
  let leaf := if es.isEmpty then "-" else toString (isLeaf t)
  let visit := String.intercalate "," ((visitInOrder t).map (wire ∘ some))
  return String.intercalate "|" [summary fresh,toString (dataOrNil t),wire (keyAndData t),toString (height t),
    leaf,visit,wire (find key t),wire (minimum t),wire (maximum t),
    wire (greatestLower key (inclusive != 0) t),wire (leastUpper key (inclusive != 0) t),summary (nodeCopy t)]
