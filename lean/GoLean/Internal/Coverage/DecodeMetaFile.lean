import GoLean.Internal.Coverage.DecodeMetaBlob
import GoLean.Internal.Coverage.DecodeMetaFileParts

namespace GoLean.Internal.Coverage.DecodeMeta

structure MetaFile where
  bytes : List Nat
  header : FileHeader
  offsets : List Nat
  lengths : List Nat

private def field (bytes : List Nat) (offset width : Nat) : Nat :=
  ((bytes.drop offset).take width).foldr (fun b n => b+256*n) 0

def readFileHeader (bytes : List Nat) : Except String MetaFile := do
  if bytes.length < 56 then throw "header"
  if bytes.take 4 != [0,99,118,109] then throw "magic"
  if field bytes 4 4 > 1 then throw "version"
  let total := field bytes 8 8
  let entries := field bytes 16 8
  let tableAt := 56 + 16*entries
  if tableAt > bytes.length then throw "package-tables"
  let offsets := (List.range entries).map (fun i => field bytes (56+8*i) 8)
  let lengths := (List.range entries).map (fun i => field bytes (56+8*(entries+i)) 8)
  if offsets.any (· > total) then throw "offset"
  if lengths.any (· > total) then throw "length"
  let size := field bytes 44 4
  if tableAt + size > bytes.length then throw "table"
  let cursor := SliceReader.newReader ((bytes.drop tableAt).take size) false
  if (StringTable.read (StringTable.newReader cursor)).2 then throw "table"
  return ⟨bytes, ⟨entries,field bytes 48 1,field bytes 49 1,(bytes.drop 24).take 16⟩,
    offsets,lengths⟩

def newFileReader (bytes : List Nat) := readFileHeader bytes

def getPackagePayload (file : MetaFile) (index : Nat) : Except String (List Nat) := do
  let some offset := file.offsets[index]? | throw "index"
  let some size := file.lengths[index]? | throw "index"
  if offset + size > file.bytes.length then throw "payload"
  return (file.bytes.drop offset).take size

def getPackageDecoder (file : MetaFile) (index : Nat) : Except String (Decoder × List Nat) := do
  let payload ← getPackagePayload file index
  return (← newDecoder payload, payload)

theorem readFileHeader_empty : readFileHeader [] = .error "header" := rfl
theorem newFileReader_read (bytes : List Nat) : newFileReader bytes = readFileHeader bytes := rfl
theorem getPackagePayload_empty (bytes : List Nat) (header : FileHeader) :
    getPackagePayload ⟨bytes,header,[],[]⟩ 0 = .error "index" := rfl
theorem getPackageDecoder_empty (bytes : List Nat) (header : FileHeader) :
    getPackageDecoder ⟨bytes,header,[],[]⟩ 0 = .error "index" := rfl

end GoLean.Internal.Coverage.DecodeMeta
