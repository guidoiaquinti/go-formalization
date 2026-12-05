import GoDiff.Math.Bits.Tuple
import GoLean.Text.Template.Parse.NewTree

open GoLean.Text.Template.Parse

private def byteWire (bytes : List Nat) : String := String.intercalate "," (bytes.map toString)

def main : IO Unit := runTuple fun row => do
  let withSlice :: capacity :: count :: tail := row
    | throw (IO.userError "expected function slice and name")
  let maps := (tail.take count.toNat).map Int.toNat
  let name := (tail.drop count.toNat).map Int.toNat
  let funcs := if withSlice == 0 then none
    else some ⟨maps, capacity.toNat, if capacity == 0 then none else some 1⟩
  let first := parseNew name funcs 0
  let second := parseNew name funcs first.2
  let tree := first.1
  let zero := tree.state
  let tokenIsZero := fun token : ParseTokenInit =>
    token.kind == 0 && token.pos == 0 && token.value.isEmpty && token.line == 0
  let zeroFields := zero.parseName.isEmpty && zero.root.isNone && zero.mode == 0 &&
    zero.text.isEmpty && zero.lexer.isNone && zero.tokens.length == 3 && zero.tokens.all tokenIsZero &&
    zero.peekCount == 0 && zero.vars.isNone && zero.treeSet.isNone && zero.actionLine == 0 &&
    zero.rangeDepth == 0 && zero.stackDepth == 0 && zero.leftDelim.isEmpty && zero.rightDelim.isEmpty
  let storedMaps := tree.funcs.map ParseFunctionSlice.maps |>.getD []
  let storedCapacity := tree.funcs.map ParseFunctionSlice.capacity |>.getD 0
  let hasBacking := (tree.funcs.bind ParseFunctionSlice.backing).isSome
  return s!"{byteWire tree.name}~{tree.funcs.isSome},{storedCapacity},{hasBacking}:{byteWire storedMaps}~{zeroFields}~{tree.identity != second.1.identity}"
