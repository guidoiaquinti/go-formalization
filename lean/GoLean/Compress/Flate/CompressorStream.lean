import GoLean.Compress.Flate.BlockWriter

namespace GoLean.Compress.Flate.CompressorStream

open BitWriter
open BlockWriter (Bytes)

structure Compressor where
  writer : BlockWriter.State
  window : Bytes
  windowEnd : Nat := 0
  sync : Bool := false
  error : Nat := 0
  huffmanOnly : Bool := false

def fresh (huffmanOnly : Bool) (sink : Nat) : Compressor :=
  ⟨BlockWriter.fresh sink (if huffmanOnly then 10 else 0),
    Array.replicate (if huffmanOnly then 32768 else 65535) 0,0,false,0,huffmanOnly⟩

private def withCore (d : Compressor) (core : Writer) : Compressor :=
  { d with writer := { d.writer with core } }

/-- Go 1.27.0 compress/flate/deflate.go:318. Preserves the compressor
error field; the result is the bit writer's sticky error. -/
def writeStoredBlock (d : Compressor) (buf : Bytes) : Compressor × Nat :=
  let core := writeStoredHeader d.writer.core (BitVec.ofNat 16 buf.size) false
  let core := if core.error == 0 then writeBytes core buf else core
  (withCore d core,core.error)

/-- Go 1.27.0 compress/flate/deflate.go:609. -/
def store (d : Compressor) : Compressor :=
  if d.windowEnd > 0 && (d.windowEnd == 65535 || d.sync) then
    let (d,error) := writeStoredBlock d (d.window.extract 0 d.windowEnd)
    { d with windowEnd := 0,error }
  else d

/-- Go 1.27.0 compress/flate/deflate.go:618. -/
def fillBlock (d : Compressor) (input : Bytes) : Nat × Compressor :=
  let count := min input.size (d.window.size-d.windowEnd)
  let window := (List.range count).foldl (fun arr i =>
    arr.set! (d.windowEnd+i) input[i]!) d.window
  (count,{ d with window,windowEnd := d.windowEnd+count })

/-- Go 1.27.0 compress/flate/deflate.go:627. -/
def deflateHuff (d : Compressor) : Compressor :=
  if (d.windowEnd < d.window.size && !d.sync) || d.windowEnd == 0 then d
  else
    let writer := BlockWriter.writeBlockHuff d.writer false
      (some (d.window.extract 0 d.windowEnd)) d.sync
    { d with writer,error := writer.core.error,windowEnd := 0 }

private def step (d : Compressor) : Compressor :=
  if d.huffmanOnly then deflateHuff d else store d

private def runWrite : Nat → Compressor → Bytes → Compressor
  | 0, d, _ => d
  | fuel+1, d, input =>
    if input.isEmpty then d
    else
      let d := if d.windowEnd == d.window.size || d.sync then step d else d
      let (count,d) := fillBlock d input
      if d.error != 0 then d
      else runWrite fuel d (input.extract count input.size)

/-- Go 1.27.0 compress/flate/deflate.go:681. The bounded byte-stream
projection has the native store or Huffman-only fill and step callbacks. -/
def write (d : Compressor) (input : Bytes) : Compressor × Nat × Nat :=
  if d.error != 0 then (d,0,d.error)
  else
    let updated := runWrite (input.size+1) d input
    (updated,if updated.error == 0 then input.size else 0,updated.error)

/-- Go 1.27.0 compress/flate/deflate.go:701. -/
def syncFlush (d : Compressor) : Compressor × Nat :=
  if d.error != 0 then (d,d.error)
  else
    let d := step { d with sync := true }
    let d :=
      if d.error != 0 then d
      else
        let core := flush (writeStoredHeader d.writer.core 0 false)
        { withCore d core with error := core.error }
    ({ d with sync := false },d.error)

private def closeSink (d : Compressor) : Compressor :=
  let core := d.writer.core
  let writer := { d.writer with
    core := { core with bits := 0,nbits := 0,nbytes := 0,previous := 0,error := 0,sink := 128 }
    wroteHuffman := false }
  { d with writer,error := 4 }

/-- Go 1.27.0 compress/flate/deflate.go:785. A successful close leaves the
closed sentinel in the compressor and detaches the output writer. -/
def close (d : Compressor) : Compressor × Nat := Id.run do
  if d.error == 4 then return (d,0)
  if d.error != 0 then return (d,d.error)
  let d := step { d with sync := true }
  if d.error != 0 then return (d,d.error)
  let core := writeStoredHeader d.writer.core 0 true
  if core.error != 0 then return (withCore d core,core.error)
  let core := flush core
  let updated := withCore d core
  if core.error != 0 then return (updated,core.error)
  return (closeSink updated,0)

/-- Public store and Huffman-only writer paths. -/
def writerWrite := write
def writerFlush := syncFlush
def writerClose := close

theorem writeStoredBlock_report (d : Compressor) (data : Bytes) :
    (writeStoredBlock d data).2 = (writeStoredBlock d data).1.writer.core.error := rfl

theorem store_empty (d : Compressor) (h : d.windowEnd = 0) : store d = d := by simp [store,h]

theorem fillBlock_empty (d : Compressor) : fillBlock d #[] = (0,d) := by simp [fillBlock]

theorem deflateHuff_empty (d : Compressor) (h : d.windowEnd = 0) :
    deflateHuff d = d := by simp [deflateHuff,h]

theorem write_sticky (d : Compressor) (data : Bytes) (h : d.error ≠ 0) :
    write d data = (d,0,d.error) := by simp [write,h]

theorem syncFlush_sticky (d : Compressor) (h : d.error ≠ 0) :
    syncFlush d = (d,d.error) := by simp [syncFlush,h]

theorem close_closed (d : Compressor) (h : d.error = 4) : close d = (d,0) := by simp [close,h]

theorem writerWrite_sticky (d : Compressor) (data : Bytes) (h : d.error ≠ 0) :
    writerWrite d data = (d,0,d.error) := write_sticky d data h

theorem writerFlush_sticky (d : Compressor) (h : d.error ≠ 0) :
    writerFlush d = (d,d.error) := syncFlush_sticky d h

theorem writerClose_closed (d : Compressor) (h : d.error = 4) :
    writerClose d = (d,0) := close_closed d h

end GoLean.Compress.Flate.CompressorStream
