import GoLean.Image.Png.Config
import GoLean.Image.Png.IDATReader
import GoLean.Image.Png.ImagePass
import GoLean.Compress.Zlib.ReaderState

namespace GoLean.Image.Png

private def collect (width : Nat) (state : IDATReader) (count : Nat) :
    Except String (List Nat) × IDATReader :=
  let step := fun (result, state) (_ : Nat) =>
    match result with
    | .error msg => (.error msg, state)
    | .ok bytes =>
      let (data, err, next) := decoderRead width (count - bytes.length) state
      (if err == "ok" then .ok (bytes ++ data)
       else .error (if err == "EOF" then "short" else err), next)
  (List.range count).foldl step (.ok [], state)

private def storedLength (bytes : List Nat) (i : Nat) : Nat := bytes[i]! + 256 * bytes[i+1]!

private def decompressStored (width : Nat) (source : IDATReader) :
    Except String (List Nat × Bool) × IDATReader := Id.run do
  let (header, source) := collect width source 2
  let .ok header := header | return (header.map (·, false), source)
  if (GoLean.Compress.Zlib.newReader header 1).isOk == false then return (.error "zlib header", source)
  let (stored, source) := collect width source 5
  let .ok stored := stored | return (stored.map (·, false), source)
  let count := storedLength stored 1
  if stored[0]! &&& 7 != 1 || storedLength stored 3 + count != 65535 then
    return (.error "deflate", source)
  let (data, source) := collect width source count
  let .ok data := data | return (data.map (·, false), source)
  let (checksum, source) := collect width source 4
  let .ok checksum := checksum | return (checksum.map (·, false), source)
  let expected := (GoLean.Hash.Adler32.checksum (data.map UInt8.ofNat)).toNat
  return (.ok (data, checksum == be32 expected), source)

private def imageFromRows (metadata : PNGMetadata) (rows : List Nat) :
    Except String (Option ImagePass) × List Nat := Id.run do
  let h := metadata.header
  let transparent := if metadata.palette.useTransparent then some metadata.palette.transparent else none
  let entries := metadata.palette.palette.length
  if h.interlace == 0 then return readImagePass h.width h.height h.cb h.depth 0 false false transparent entries rows
  let (allocated, _) := readImagePass h.width h.height h.cb h.depth 0 true true transparent entries []
  let step := fun (current, input) pass =>
    match current with
    | .ok (some dst) =>
      let (result, rest) := readImagePass h.width h.height h.cb h.depth pass true false transparent entries input
      let merged := result.map (fun src => some (src.map (fun image => mergePassInto dst image pass) |>.getD dst))
      (merged, rest)
    | _ => (current, input)
  return (List.range 7).foldl step (allocated, rows)

/-- Go 1.27.0, src/image/png/reader.go:363–409, with a single stored
DEFLATE block as the zlib backend. -/
def decoderDecode (width : Nat) (metadata : PNGMetadata) (source : IDATReader) :
    Except String (Option ImagePass) × IDATReader := Id.run do
  let (inflated, source) := decompressStored width source
  let .ok (rows, checksumOK) := inflated | return (inflated.map (fun _ => none), source)
  let (result, rest) := imageFromRows metadata rows
  let .ok _ := result | return (result, source)
  if !rest.isEmpty then return (.error "too much", source)
  if !checksumOK then return (.error "zlib checksum", source)
  if source.remaining != 0 then return (.error "too much", source)
  return (result, source)

/-- Go 1.27.0, src/image/png/reader.go:854–861. -/
def parseIDAT (width length : Nat) (metadata : PNGMetadata) (input : List Nat) :
    Except String (Option ImagePass) × List Nat :=
  let (result, source) := decoderDecode width metadata ⟨input, length, chunkCRC [73,68,65,84]⟩
  match result with
  | .error _ => (result, source.input)
  | .ok _ =>
    let (err, consumed) := verifyChecksum source.crc source.input
    (if err == "ok" then result else .error err, source.input.drop consumed)

private def readChunks (width : Nat) (metadata : PNGMetadata) (input : List Nat)
    (image : Option ImagePass) : Nat → Except String (Option ImagePass)
  | 0 => .error "short"
  | fuel + 1 =>
    let (err, consumed, next) := parseChunk width metadata input false
    if err == "IDAT" then
      let length := (input.take 4).foldl (fun x b => 256*x+b) 0
      let (decoded, tail) := parseIDAT width length next (input.drop consumed)
      match decoded with
      | .error e => .error (if e == "EOF" then "short" else e)
      | .ok image => readChunks width next tail image fuel
    else if err != "ok" then .error (if err == "EOF" then "short" else err)
    else if next.stage == 5 then .ok image
    else readChunks width next (input.drop consumed) image fuel

/-- Go 1.27.0, src/image/png/reader.go:969–986. -/
def decode (width : Nat) (input : List Nat) : Except String (Option ImagePass) :=
  let (err, consumed) := checkHeader input
  if err != "ok" then .error (if err == "EOF" then "short" else err)
  else readChunks width {} (input.drop consumed) none (input.length + 1)

theorem decoderDecode_empty (metadata : PNGMetadata) :
    (decoderDecode 64 metadata ⟨[],1,0⟩).1 = .error "short" := rfl
theorem parseIDAT_empty (metadata : PNGMetadata) :
    (parseIDAT 64 1 metadata []).1 = .error "short" := rfl
theorem decode_empty (width : Nat) : decode width [] = .error "short" := rfl

end GoLean.Image.Png
