namespace GoLean.Compiler.RuntimeCursor

structure Cursor where
  symbol : Nat
  offset : BitVec 64
  typ : Nat

structure ArrayCursor where
  cursor : Cursor
  count : Nat

def newCursor (symbol : Nat) (offset : BitVec 64) (typ : Nat) : Cursor :=
  ⟨symbol,offset,typ⟩

def cursorField (c : Cursor) (fieldOffset : BitVec 64) (fieldType : Nat) : Cursor :=
  ⟨c.symbol,c.offset+fieldOffset,fieldType⟩

def cursorElem (c : Cursor) (index elemSize : Nat) (elemType : Nat) : Cursor :=
  cursorField c (BitVec.ofNat 64 (index*elemSize)) elemType

def newArrayCursor (symbol : Nat) (offset : BitVec 64) (elemType count : Nat) : ArrayCursor :=
  ⟨newCursor symbol offset elemType,count⟩

def arrayCursorElem (c : ArrayCursor) (index elemSize : Nat) : Cursor :=
  cursorElem c.cursor index elemSize c.cursor.typ

def modifyArray (c : Cursor) (elemType elemSize previous count : Nat) : ArrayCursor × Int :=
  let delta := (Int.ofNat count-Int.ofNat previous)*Int.ofNat elemSize
  (newArrayCursor c.symbol c.offset elemType count,(BitVec.ofInt 64 delta).toInt)

theorem newCursor_symbol (s t : Nat) (o : BitVec 64) : (newCursor s o t).symbol = s := rfl

theorem cursorField_type (c : Cursor) (o : BitVec 64) (t : Nat) : (cursorField c o t).typ = t := rfl

theorem cursorElem_offset (c : Cursor) : (cursorElem c 2 8 5).offset = c.offset+16 := rfl

theorem newArrayCursor_count (s t n : Nat) (o : BitVec 64) : (newArrayCursor s o t n).count = n := rfl

theorem arrayCursorElem_type (c : ArrayCursor) (i size : Nat) :
    (arrayCursorElem c i size).typ = c.cursor.typ := rfl

theorem modifyArray_shrink (c : Cursor) : (modifyArray c 1 8 3 1).2 = -16 := rfl

end GoLean.Compiler.RuntimeCursor
