import GoLean.Image.Gif.Screen
import GoLean.Image.Gif.Extensions
import GoLean.Image.Gif.FrameLayout
import GoLean.Compress.Lzw.ReaderDecode

namespace GoLean.Image.Gif

open GoLean.Compress.Lzw (Decoder readerDecode)

private def readCode (need bits buffered : Nat) (reader : BlockReader) :
    Nat → Except String (Nat × Nat × Nat) × BlockReader
  | 0 => (.error "data", reader)
  | fuel + 1 =>
    if buffered ≥ need then (.ok (bits % 2^need, bits >>> need, buffered - need), reader)
    else
      let (byte, err, next) := blockReaderReadByte reader
      if err != "ok" then (.error (if err == "EOF" then "EOF" else "data"), next)
      else readCode need (bits ||| (byte <<< buffered)) (buffered + 8) next fuel

private def decodePixels (lzw : Decoder) (bits buffered : Nat) (reader : BlockReader) :
    Nat → List Nat × String × BlockReader
  | 0 => ([], "data", reader)
  | fuel + 1 =>
    let (result, reader) := readCode lzw.width bits buffered reader 3
    match result with
    | .error err => (lzw.output.toList, err, reader)
    | .ok (code, bits, buffered) =>
      let next := readerDecode lzw [Int.ofNat code]
      if next.error == "unexpectedEOF" then
        decodePixels {next with output := next.unread, unread := #[], error := "ok"} bits buffered reader fuel
      else (next.unread.toList, if next.error == "EOF" then "EOF" else "data", reader)

structure GIFFrame where
  bounds : FrameBounds
  pixels : List Nat
  palette : List (List Nat)
  delay : Nat
  disposal : Nat

structure GIFDecoder where
  screen : Screen
  ext : ExtensionState
  frames : List GIFFrame := []

private def rgba (rgb : List Nat) : List (List Nat) :=
  (List.range (rgb.length / 3)).map fun i => (rgb.drop (3 * i)).take 3 ++ [255]

private def transparency (palette : List (List Nat)) (ext : ExtensionState) : List (List Nat) :=
  if ext.hasTransparent then
    (List.range (max palette.length (ext.transparent + 1))).map fun i =>
      if i == ext.transparent then [0,0,0,0] else palette[i]?.getD [0,0,0,0]
  else palette

/-- Go 1.27.0, src/image/gif/reader.go:383–488.
The bounded LZW pass models one decoder output-buffer fill. -/
def readImageDescriptor (state : GIFDecoder) (keepAll : Bool) : String × GIFDecoder := Id.run do
  let (result, fields, input) := newImageFromDescriptor state.screen.width state.screen.height state.ext.input
  let state := {state with ext := {state.ext with input}}
  let .ok bounds := result | return (match result with | .error e => e | _ => "bounds", state)
  let flags := fields.getD 0
  let (colors, colorErr, input) := if flags.testBit 7 then readColorTable flags input
    else (state.screen.colors, if state.screen.colors.isEmpty then "no palette" else "ok", input)
  let state := {state with ext := {state.ext with input}}
  if colorErr != "ok" then return (colorErr, state)
  let palette := transparency (rgba colors) state.ext
  let (width, err, input) := readByte input
  let state := {state with ext := {state.ext with input}}
  if err != "ok" then return ("data", state)
  if width < 2 || width > 8 then return ("width", state)
  let count := bounds.width * bounds.height
  let reader : BlockReader := {input}
  let (pixels, err, reader) := decodePixels (Decoder.fresh width) 0 0 reader (input.length * 3 + 1)
  let state := {state with ext := {state.ext with input := reader.input}}
  if pixels.length < count then return (if err == "EOF" then "not enough" else "data", state)
  if pixels.length > count then return ("extra", state)
  if err != "EOF" then return ("data", state)
  let (err, reader) := blockReaderClose reader
  let state := {state with ext := {state.ext with input := reader.input}}
  if err != "ok" then return (if err == "extra" then "extra" else "data", state)
  if pixels.any (fun byte => byte ≥ palette.length) then return ("pixel", state)
  let pixels := if flags.testBit 6 then (uninterlace bounds.width bounds.height pixels.toArray).toList else pixels
  let frame : GIFFrame := ⟨bounds, pixels, palette, state.ext.delay, state.ext.disposal⟩
  let state := { state with
    frames := if keepAll || state.frames.isEmpty then state.frames ++ [frame] else state.frames
    ext := {state.ext with delay := 0, hasTransparent := false} }
  return ("ok", state)

private def frames (keepAll : Bool) (state : GIFDecoder) : Nat → String × GIFDecoder
  | 0 => ("frames", state)
  | fuel + 1 =>
    let (label, err, input) := readByte state.ext.input
    let state := {state with ext := {state.ext with input}}
    if err != "ok" then ("frames", state)
    else if label == 59 then (if state.frames.isEmpty then "missing" else "ok", state)
    else if label == 33 then
      let (err, ext) := readExtension state.ext
      let next := {state with ext}
      if err == "ok" then frames keepAll next fuel else ("extension", next)
    else if label == 44 then
      let (err, next) := readImageDescriptor state keepAll
      if err != "ok" || (!keepAll && !next.frames.isEmpty) then (err, next)
      else frames keepAll next fuel
    else ("unknown", state)

/-- Go 1.27.0, src/image/gif/reader.go:223–271. -/
def decoderDecode (input : List Nat) (configOnly keepAll : Bool) : String × GIFDecoder :=
  let (screen, err, input) := readHeaderAndScreenDescriptor input
  let state : GIFDecoder := ⟨screen, {input, delay := 0, disposal := 0, transparent := 0, hasTransparent := false}, []⟩
  if err != "ok" || configOnly then (err, state)
  else frames keepAll state (input.length + 1)

def decode (input : List Nat) : String × Option GIFFrame :=
  let (err, state) := decoderDecode input false false
  (err, if err == "ok" then state.frames.head? else none)

def decodeAll (input : List Nat) : String × Option GIFDecoder :=
  let (err, state) := decoderDecode input false true
  (err, if err == "ok" then some state else none)

theorem readImageDescriptor_empty (state : GIFDecoder) (keepAll : Bool)
    (empty : state.ext.input = []) : (readImageDescriptor state keepAll).1 = "short" := by
  simp [readImageDescriptor, empty, newImageFromDescriptor, readFull]

theorem decoderDecode_empty (config keepAll : Bool) :
    (decoderDecode [] config keepAll).1 = "header" := rfl
theorem decode_empty : decode [] = ("header", none) := rfl
theorem decodeAll_empty : decodeAll [] = ("header", none) := rfl

end GoLean.Image.Gif
