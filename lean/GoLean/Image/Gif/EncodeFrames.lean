import GoLean.Image.Gif.WriteHeader
import GoLean.Compress.Lzw.WriterFlow

namespace GoLean.Image.Gif

open GoLean.Compress.Lzw (WriterFlow writerWrite writerClose)

structure IndexedFrame where
  left : Int
  top : Int
  width : Nat
  height : Nat
  stride : Nat
  pixels : List Nat
  palette : List (PaletteColor × Bool)

private def le16 (x : Int) : List Nat :=
  [(x % 256).toNat, ((x / 256) % 256).toNat]

private def packedCodes (codes : List (Nat × Nat)) : List Nat :=
  let (bytes, word, used) := codes.foldl (fun (bytes, word, used) (width, code) =>
    let word := word ||| (code <<< used)
    let used := used + width
    let bytes := bytes ++ (List.range (used / 8)).map (fun i => (word >>> (8 * i)) % 256)
    (bytes, word >>> (8 * (used / 8)), used % 8)) (([] : List Nat), 0, 0)
  if used == 0 then bytes else bytes ++ [word]

private def selectTransparent : List (PaletteColor × Bool) → Nat → Except String (Option Nat)
  | [], _ => .ok none
  | (.missing, _) :: _, _ => .error "nil"
  | (_, transparent) :: rest, index =>
    if transparent then .ok (some index) else selectTransparent rest (index + 1)

/-- Go 1.27.0, src/image/gif/writer.go:230–343.
The encoded global palette is supplied, as is whether the palettes alias.
The output sink is modeled by its successful byte stream. -/
def writeImageBlock (screenWidth screenHeight : Int) (global : List Nat) (aliases : Bool)
    (m : IndexedFrame) (delay : Int) (disposal : Nat) : String × List Nat := Id.run do
  if m.palette.isEmpty then return ("empty palette", [])
  let right := m.left + Int.ofNat m.width
  let bottom := m.top + Int.ofNat m.height
  if m.left < 0 || m.top < 0 || right ≥ 65536 || bottom ≥ 65536 then return ("large", [])
  if m.width != 0 && m.height != 0 && (right > screenWidth || bottom > screenHeight) then
    return ("bounds", [])
  let .ok transparent := selectTransparent m.palette 0 | return ("nil", [])
  let control := if delay > 0 || disposal != 0 || transparent.isSome then
    [33,249,4,((disposal <<< 2) ||| (if transparent.isSome then 1 else 0)) % 256] ++
    le16 delay ++ [transparent.getD 0 % 256,0] else []
  let descriptor := [44] ++ le16 m.left ++ le16 m.top ++ le16 (Int.ofNat m.width) ++ le16 (Int.ofNat m.height)
  let exponent := log2 (Int.ofNat m.palette.length)
  let (err, count, localTable) := encodeColorTable (List.replicate 768 0) (m.palette.map Prod.fst) exponent
  if !aliases && err != "ok" then return (err, control ++ descriptor)
  let table := if aliases || (count ≤ global.length && colorTablesMatch global localTable m.palette.length transparent)
    then [0] else [128 ||| exponent] ++ localTable.take count
  let width := max 2 (exponent + 1)
  let data := (List.range m.height).flatMap (fun i => (m.pixels.drop (i * m.stride)).take m.width)
  let (_, err, lzw) := writerWrite (WriterFlow.fresh width) data
  let output := control ++ descriptor ++ table ++ [width]
  if err != "ok" then return (err, output)
  let (_, lzw) := writerClose lzw
  let (_, writer) := blockWriterWrite {} (packedCodes lzw.attempted)
  return ("ok", output ++ (blockWriterClose writer).output)

structure GIFEncoding where
  header : HeaderInfo
  frames : List IndexedFrame
  delays : List Int
  disposal : Option (List Nat)
  defaultScreen : Bool
  alias : Bool

/-- Go 1.27.0, src/image/gif/writer.go:361–405, with a successful sink. -/
def encodeAll (config : GIFEncoding) : String × List Nat := Id.run do
  let some first := config.frames.head? | return ("empty", [])
  if config.frames.length != config.delays.length then return ("delay", [])
  if config.disposal.any (fun ds => ds.length != config.frames.length) then return ("disposal", [])
  let header := if config.defaultScreen then
    {config.header with width := first.left + Int.ofNat first.width, height := first.top + Int.ofNat first.height}
    else config.header
  let header := {header with frames := config.frames.length}
  let written := writeHeader header {}
  if written.paletteError != "ok" then return (written.paletteError, written.writer.output)
  let (_, _, colors) := encodeColorTable (List.replicate 768 0) header.palette
    (Int.ofNat (log2 (Int.ofNat header.palette.length)))
  let global := colors.take written.globalCount
  let (status, data) := config.frames.zipIdx.foldl (fun (status, data) (frame, i) =>
    if status != "ok" then (status, data)
    else
      let disposal := (config.disposal.getD [])[i]?.getD 0
      let (status, output) := writeImageBlock header.width header.height global config.alias frame config.delays[i]! disposal
      (status, data ++ output)) ("ok", written.writer.output)
  return (status, if status == "ok" then data ++ [59] else data)

/-- Go 1.27.0, src/image/gif/writer.go:407–463 for a pre-paletted image
whose palette fits the configured color budget. -/
def encode (frame : IndexedFrame) : String × List Nat :=
  if frame.width ≥ 65536 || frame.height ≥ 65536 then ("large image", [])
  else
    let translated := {frame with left := 0, top := 0}
    let header : HeaderInfo := ⟨Int.ofNat frame.width, Int.ofNat frame.height, 0, 1, 0, frame.palette.map Prod.fst⟩
    encodeAll ⟨header, [translated], [0], none, false, true⟩

theorem writeImageBlock_emptyPalette (w h : Int) (global : List Nat) (aliases : Bool)
    (m : IndexedFrame) (delay : Int) (disposal : Nat) (empty : m.palette = []) :
    writeImageBlock w h global aliases m delay disposal = ("empty palette", []) := by
  simp [writeImageBlock, empty]

theorem encodeAll_empty (config : GIFEncoding) (empty : config.frames = []) :
    encodeAll config = ("empty", []) := by simp [encodeAll, empty]

theorem encode_largeWidth (m : IndexedFrame) (large : 65536 ≤ m.width) :
    encode m = ("large image", []) := by simp [encode, large]

end GoLean.Image.Gif
