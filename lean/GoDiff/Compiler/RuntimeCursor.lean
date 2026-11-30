import GoLean.Compiler.RuntimeCursor
import GoDiff.Math.Bits.Tuple

open GoLean.Compiler.RuntimeCursor

private def wire (c : Cursor) := s!"{c.symbol},{c.offset.toInt},{c.typ}"
private def array (c : ArrayCursor) := s!"{wire c.cursor},{c.count}"

def main : IO Unit := runTuple fun row => do
  let [symbol,off,tag,index,count,newCount,field] := row |
    throw (IO.userError "expected a cursor geometry")
  let s := symbol.toNat
  let off := BitVec.ofInt 64 off
  let elem := tag.toNat
  let size := ([1,2,4,8,24] : List Nat)[elem]?.getD 0
  let fieldOffset := ([0,8,16] : List Nat)[field.toNat]?.getD 0
  let fieldType := ([0,3,1] : List Nat)[field.toNat]?.getD 0
  let count := count.toNat
  let c := newCursor s off 5
  let a := newArrayCursor s off elem count
  let (modified,delta) := modifyArray c elem size count newCount.toNat
  return String.intercalate "|" [wire c, wire (cursorField c (BitVec.ofNat 64 fieldOffset) fieldType),
    wire (cursorElem c index.toNat size elem),array a,wire (arrayCursorElem a index.toNat size),s!"{array modified},{delta}"]
