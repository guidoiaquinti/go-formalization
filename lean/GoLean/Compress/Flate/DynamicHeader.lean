import GoLean.Compress.Flate.BitWriter
import GoLean.Compress.Flate.CodegenHeader

namespace GoLean.Compress.Flate.DynamicHeader

open BitWriter

private def emitWidths (w : Writer) (codes : Array HCode) (count : Nat) : Writer :=
  (codegenOrder.take count).foldl (fun q i => writeBits q ((hCodeLen codes[i]!).zeroExtend 32) 3) w

private def repeatWidth (symbol : Nat) : UInt8 :=
  if symbol == 16 then 2 else if symbol == 17 then 3 else if symbol == 18 then 7 else 0

/-- Go 1.27.0 compress/flate/huffman_bit_writer.go:475. The input pairs
decode the codegen buffer through its sentinel. -/
def writeDynamicHeader (w : Writer) (literals offsets count : Nat) (eof : Bool)
    (codes : Array HCode) (stream : List (Nat × Nat)) : Writer :=
  if w.error != 0 then w
  else
    let q := writeBits w (if eof then 5 else 4) 3
    let q := writeBits q (BitVec.ofNat 32 (literals - 257)) 5
    let q := writeBits q (BitVec.ofNat 32 (offsets - 1)) 5
    let q := writeBits q (BitVec.ofNat 32 (count - 4)) 4
    stream.foldl (fun q (symbol, extra) =>
      let coded := writeCode q codes[symbol]!
      let width := repeatWidth symbol
      if width == 0 then coded else writeBits coded (BitVec.ofNat 32 extra) width)
      (emitWidths q codes count)

structure State where
  core : Writer
  wroteHuffman : Bool
  penalty : Nat
  encoderSizes : List Nat

/-- Abstracts allocation identity of the four fresh, mutually distinct encoders. -/
def newHuffmanBitWriter (sink : Nat) : State :=
  ⟨⟨0, 0, 0, Array.replicate 264 0, 0, 0, 0, sink, []⟩, false, 0, [286, 286, 30, 19]⟩

def reset (w : State) (sink : Nat) : State :=
  { w with
    core := { w.core with sink, bits := 0, nbits := 0, nbytes := 0, error := 0, previous := 0 }
    wroteHuffman := false }

theorem writeDynamicHeader_sticky (w : Writer) (l o n : Nat) (eof : Bool)
    (codes : Array HCode) (stream : List (Nat × Nat)) (failed : w.error ≠ 0) :
    writeDynamicHeader w l o n eof codes stream = w := by simp [writeDynamicHeader, failed]

theorem newHuffmanBitWriter_sizes (sink : Nat) :
    (newHuffmanBitWriter sink).encoderSizes = [286, 286, 30, 19] := rfl

theorem reset_preserves (w : State) (sink : Nat) :
    (reset w sink).penalty = w.penalty ∧ (reset w sink).core.buffer = w.core.buffer := ⟨rfl, rfl⟩

end GoLean.Compress.Flate.DynamicHeader
