import GoDiff.Math.Bits.Tuple
import GoLean.Image.Png.Chunk

open GoLean.Image.Png

private def render (bytes : List Nat) : String := String.intercalate "," (bytes.map toString)

private def writeResult (state : ChunkWriter) : String :=
  s!"{state.err}:{state.attempts}:{render state.bytes}"

def main : IO Unit := runTuple fun row => do
  let failure :: prefailed :: length :: signatureSize :: corruptSignature :: checksumSize :: corruptChecksum :: raw := row
    | throw (IO.userError "expected PNG chunk case")
  let payload := raw.map Int.toNat
  let state : ChunkWriter := {failure := failure.toNat, err := prefailed == 1}
  let written := writeChunk state [116,69,88,116] payload
  let ending := writeIEND state
  let (accepted, idat) := encoderWrite state payload
  let signature := if corruptSignature == 1 then 0 :: pngSignature.drop 1 else pngSignature
  let (headerErr, headerRead) := checkHeader ((signature ++ [13]).take signatureSize.toNat)
  let crc := chunkCRC [73,69,78,68]
  let checksum := (be32 (if corruptChecksum == 1 then crc ^^^ 1 else crc) ++ [13]).take checksumSize.toNat
  let (checkErr, checkRead) := verifyChecksum crc checksum
  let (endErr, endRead) := parseIEND length.toNat crc checksum
  return s!"{writeResult written}|{writeResult ending}|{accepted}:{writeResult idat}|{headerErr}:{headerRead}|{checkErr}:{checkRead}|{endErr}:{endRead}|{render (formatError payload)}|{render (unsupportedError payload)}"
