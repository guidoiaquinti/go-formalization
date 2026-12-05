import GoLean.Image.Jpeg.WriterMarkers

namespace GoLean.Image.Jpeg

/-- Go 1.27.0 image/jpeg/writer.go:271–290. The table and symbol indices
are within bounds and the magnitude fits the two-byte lookup. -/
def emitHuff (s : MarkerWriter) (table symbol : Nat) : MarkerWriter :=
  let word := initHuffmanLUTs[table]![symbol]!
  emit s (word % 2^24) (word >>> 24)

private def bitCount (a : Nat) : Nat := if a == 0 then 0 else a.log2 + 1

def emitHuffRLE (s : MarkerWriter) (table run : Nat) (value : Int) : MarkerWriter :=
  let a := value.natAbs
  let b := if value < 0 then value - 1 else value
  let width := if a < 256 then bitCount a else 8 + bitCount (a >>> 8)
  let next := emitHuff s table ((run <<< 4) ||| width)
  if width == 0 then next
  else emit next (b % (2^width : Nat)).toNat width

theorem emitHuff_luminanceDCZero (s : MarkerWriter) :
    emitHuff s 0 0 = emit s 0 2 := rfl

theorem emitHuffRLE_zero (s : MarkerWriter) (table run : Nat) :
    emitHuffRLE s table run 0 = emitHuff s table (run <<< 4) := by
  simp [emitHuffRLE, bitCount]

end GoLean.Image.Jpeg
