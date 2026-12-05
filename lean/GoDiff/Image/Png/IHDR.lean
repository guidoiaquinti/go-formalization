import GoDiff.Math.Bits.Tuple
import GoLean.Image.Png.IHDR

open GoLean.Image.Png

def main : IO Unit := runTuple fun row => do
  let [nativeWidth, length, w, h, depth, color, compression, filter, interlace, count, corrupt, cb, level] := row
    | throw (IO.userError "expected PNG IHDR case")
  let data := be32 w.toNat ++ be32 h.toNat ++ [depth.toNat,color.toNat,compression.toNat,filter.toNat,interlace.toNat]
  let crc := chunkCRC ([73,72,68,82] ++ data)
  let input := (data ++ be32 (if corrupt == 1 then crc ^^^ 1 else crc) ++ [47]).take count.toNat
  let (err, consumed, state) := parseIHDR nativeWidth.toNat length.toNat input
  let output := (writeIHDR (w.toNat % 20) (h.toNat % 20) cb.toNat).bytes
  return s!"{err}|{consumed}|{state.width}|{state.height}|{state.depth}|{state.cb}|{state.interlace}|{cbPaletted cb}|{cbTrueColor cb}|{levelToZlib level}|{String.intercalate "," (output.map toString)}"
