import GoLean.Hash.CRC32.Generic

namespace GoLean.Image.Png

private def ascii (s : String) : List Nat := s.toUTF8.data.toList.map UInt8.toNat

def formatError (detail : List Nat) : List Nat := ascii "png: invalid format: " ++ detail
def unsupportedError (detail : List Nat) : List Nat := ascii "png: unsupported feature: " ++ detail

def pngSignature : List Nat := [137, 80, 78, 71, 13, 10, 26, 10]

def be32 (value : Nat) : List Nat :=
  [value / 2^24 % 256, value / 2^16 % 256, value / 2^8 % 256, value % 256]

def chunkCRC (bytes : List Nat) : Nat :=
  let crc := GoLean.Hash.CRC32.simpleUpdate 0
    (some (GoLean.Hash.CRC32.simpleMakeTable 0xedb88320)) (bytes.map UInt8.ofNat)
  (crc.getD 0).toNat

private def checkBytes (expected input : List Nat) (mismatch : String) : String × Nat :=
  if input.isEmpty then ("EOF", 0)
  else if input.length < expected.length then ("short", input.length)
  else (if input.take expected.length == expected then "ok" else mismatch, expected.length)

/-- Go 1.27.0, src/image/png/reader.go:946–965. -/
def verifyChecksum (crc : Nat) (input : List Nat) : String × Nat :=
  checkBytes (be32 crc) input "checksum"

def checkHeader (input : List Nat) : String × Nat := checkBytes pngSignature input "signature"

/-- Go 1.27.0, src/image/png/reader.go:863–869. -/
def parseIEND (length crc : Nat) (input : List Nat) : String × Nat :=
  if length != 0 then ("length", 0) else verifyChecksum crc input

structure ChunkWriter where
  bytes : List Nat := []
  attempts : Nat := 0
  failure : Nat := 0
  err : Bool := false

private def put (state : ChunkWriter) (bytes : List Nat) : ChunkWriter :=
  if state.err then state
  else
    let attempts := state.attempts + 1
    if attempts == state.failure then {state with attempts, err := true}
    else {state with attempts, bytes := state.bytes ++ bytes}

/-- Go 1.27.0, src/image/png/writer.go:96–123.
The payload length fits uint32, the name has four bytes, and the sink accepts
each operation in full or fails before accepting bytes. -/
def writeChunk (state : ChunkWriter) (name payload : List Nat) : ChunkWriter :=
  let tag := name.take 4
  let header := be32 payload.length ++ tag
  let footer := be32 (chunkCRC (tag ++ payload))
  put (put (put state header) payload) footer

def writeIEND (state : ChunkWriter) : ChunkWriter := writeChunk state (ascii "IEND") []

def encoderWrite (state : ChunkWriter) (payload : List Nat) : Nat × ChunkWriter :=
  let next := writeChunk state (ascii "IDAT") payload
  (if next.err then 0 else payload.length, next)

theorem formatError_empty : formatError [] = ascii "png: invalid format: " := rfl
theorem unsupportedError_empty : unsupportedError [] = ascii "png: unsupported feature: " := rfl
theorem verifyChecksum_empty (crc : Nat) : verifyChecksum crc [] = ("EOF", 0) := rfl
theorem checkHeader_empty : checkHeader [] = ("EOF", 0) := rfl
theorem parseIEND_length (length crc : Nat) (bytes : List Nat) (bad : length ≠ 0) :
    parseIEND length crc bytes = ("length", 0) := by simp [parseIEND, bad]
theorem writeChunk_sticky (state : ChunkWriter) (tag data : List Nat) (failed : state.err = true) :
    writeChunk state tag data = state := by simp [writeChunk, put, failed]
theorem writeIEND_sticky (state : ChunkWriter) (failed : state.err = true) :
    writeIEND state = state := writeChunk_sticky state _ _ failed
theorem encoderWrite_sticky (state : ChunkWriter) (data : List Nat) (failed : state.err = true) :
    encoderWrite state data = (0, state) := by simp [encoderWrite, writeChunk_sticky state _ _ failed, failed]

end GoLean.Image.Png
