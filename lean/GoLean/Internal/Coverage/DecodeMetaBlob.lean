import GoLean.Internal.Coverage.StringTableWire

namespace GoLean.Internal.Coverage.DecodeMeta

structure Header where
  length : Nat
  name : Nat
  path : Nat
  modulePath : Nat
  functions : Nat

private def word (bytes : List Nat) (atByte : Nat) : Nat :=
  ((bytes.drop atByte).take 4).foldr (fun b n => b+256*n) 0

def readHeader (bytes : List Nat) : Option Header :=
  if bytes.length < 44 then none else
    some ⟨word bytes 0, word bytes 4, word bytes 8, word bytes 12, word bytes 40⟩

def readStringTable (bytes : List Nat) (header : Header) : Except String StringTable.Reader :=
  let offset := (44 + 4*header.functions) % 2^32
  if offset > bytes.length then .error "table-seek"
  else
    let source : SliceReader.Reader := ⟨bytes, false, BitVec.ofNat 64 offset⟩
    let (result, failed) := StringTable.read (StringTable.newReader source)
    if failed then .error "table-decode" else .ok result

structure Decoder where
  bytes : List Nat
  header : Header
  table : StringTable.Reader

def newDecoder (bytes : List Nat) : Except String Decoder := do
  let some header := readHeader bytes | throw "header"
  return ⟨bytes, header, ← readStringTable bytes header⟩

def packagePath (d : Decoder) := StringTable.get d.table d.header.path
def packageName (d : Decoder) := StringTable.get d.table d.header.name
def modulePath (d : Decoder) := StringTable.get d.table d.header.modulePath
def numFuncs (d : Decoder) := d.header.functions

private def takeULEB : Nat → SliceReader.Reader → Option (List Nat)
  | 0, _ => some []
  | n+1, cursor => do
    let (next, value) := SliceReader.readULEB128 cursor
    return (← value) :: (← takeULEB n next)

structure Function where
  name : List Nat
  file : List Nat
  units : List Nat
  literal : Bool

def readFunc (d : Decoder) (index : Nat) : Except String Function :=
  if index ≥ numFuncs d then .error "index" else do
    let location := (44+4*index) % 2^32
    if location + 4 > d.bytes.length then throw "offset-read"
    let offset := word d.bytes location
    if offset < location || offset > d.header.length then throw "offset-invalid"
    if offset > d.bytes.length then throw "offset-seek"
    let cursor : SliceReader.Reader := ⟨d.bytes, false, BitVec.ofNat 64 offset⟩
    let (next, count) := SliceReader.readULEB128 cursor
    let some count := count | throw "function-decode"
    let count := count % 2^32
    if count > d.bytes.length then throw "function-decode"
    let some (name :: file :: fields) := takeULEB (3+5*count) next | throw "function-decode"
    let some name := StringTable.get d.table (name % 2^32) | throw "string-index"
    let some file := StringTable.get d.table (file % 2^32) | throw "string-index"
    return ⟨name, file, (fields.take (5*count)).map (· % 2^32), fields.getLastD 0 != 0⟩

theorem readHeader_empty : readHeader [] = none := rfl
theorem readStringTable_seek (bytes : List Nat) (h : Header)
    (out : (44 + 4*h.functions) % 2^32 > bytes.length) :
    readStringTable bytes h = .error "table-seek" := by simp [readStringTable, out]
theorem newDecoder_empty : newDecoder [] = .error "header" := rfl
theorem packagePath_value (d : Decoder) : packagePath d = StringTable.get d.table d.header.path := rfl
theorem packageName_value (d : Decoder) : packageName d = StringTable.get d.table d.header.name := rfl
theorem modulePath_value (d : Decoder) : modulePath d = StringTable.get d.table d.header.modulePath := rfl
theorem numFuncs_value (d : Decoder) : numFuncs d = d.header.functions := rfl
theorem readFunc_index (d : Decoder) (i : Nat) (invalid : i ≥ numFuncs d) :
    readFunc d i = .error "index" := by simp [readFunc, invalid]

end GoLean.Internal.Coverage.DecodeMeta
