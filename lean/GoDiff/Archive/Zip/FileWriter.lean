import GoDiff.Math.Bits.Tuple
import GoLean.Archive.Zip.FileWriter

open GoLean.Archive.Zip

def main : IO Unit := runTuple fun row => do
  let closed :: raw :: flags :: written :: writeError :: closeError :: descriptorError ::
      rawCount :: compressed :: crc :: input := row |
    throw (IO.userError "expected file-writer state, callbacks and input bytes")
  let state : FileWriteState := ⟨closed != 0, raw != 0, BitVec.ofInt 64 rawCount, BitVec.ofInt 32 crc⟩
  let (count, err, next, calls) := fileWriterWrite state (input.map Int.toNat) written.toNat (writeError != 0)
  let header : FileCloseHeader := ⟨17, 18, 19, (BitVec.ofInt 64 compressed ^^^ 1).toNat, (BitVec.ofInt 64 rawCount ^^^ 2).toNat, 22⟩
  let result := fileWriterClose header state (flags != 0) (closeError != 0) (descriptorError != 0)
    (BitVec.ofInt 64 compressed)
  let h := result.header
  let packet := result.descriptor.map (fun bytes => String.intercalate "," (bytes.map toString)) |>.getD "none"
  return s!"{count}:{err}:{next.count.toNat}:{next.crc.toNat}:{calls}|{if result.closed then 1 else 0}:{result.error}:{result.compressorCalls}:{h.crc}:{h.compressed}:{h.uncompressed}:{h.largeCompressed}:{h.largeUncompressed}:{h.version}:{packet}"
