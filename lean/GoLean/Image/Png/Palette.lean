import GoLean.Image.Png.IHDR

namespace GoLean.Image.Png

abbrev Color := Nat × Nat × Nat × Nat

structure PaletteState where
  palette : List Color := []
  transparent : List Nat := [0,0,0,0,0,0]
  useTransparent : Bool := false

private def short (data : List Nat) : String := if data.isEmpty then "EOF" else "short"
private def rgb : List Nat → List Color
  | r :: g :: b :: rest => (r,g,b,255) :: rgb rest
  | _ => []

/-- Go 1.27.0, src/image/png/reader.go:229–261. -/
def parsePLTE (cb : Int) (depth length : Nat) (input : List Nat) :
    String × Nat × PaletteState := Id.run do
  let count := length / 3
  if length % 3 != 0 || count == 0 || count > 256 || count > 2^depth then
    return ("length", 0, {})
  if input.length < length then return (short input, input.length, {})
  let data := input.take length
  let state : PaletteState := { palette := if cbPaletted cb then rgb data else [] }
  if !cbPaletted cb && !cbTrueColor cb && cb != 11 && cb != 15 then
    return ("type", length, state)
  let (status, used) := verifyChecksum (chunkCRC ([80,76,84,69] ++ data)) (input.drop length)
  return (status, length + used, state)

private def setAlpha (palette : List Color) : List Nat → List Color
  | [] => palette
  | a :: rest =>
    let (r,g,b,_) := palette.headD (0,0,0,255)
    (r,g,b,a) :: setAlpha palette.tail rest

/-- Go 1.27.0, src/image/png/reader.go:263–321.
Unexposed palette entries are initialized to opaque black by PLTE. -/
def parseTRNS (cb : Int) (length : Nat) (input : List Nat) (state : PaletteState) :
    String × Nat × PaletteState := Id.run do
  let gray := ([1,2,3,4,12] : List Int).contains cb
  let palette := cbPaletted cb
  if !gray && !palette && !cbTrueColor cb then return ("type", 0, state)
  if (gray && length != 2) || (cbTrueColor cb && length != 6) || (palette && length > 256) then
    return ("length", 0, state)
  if input.length < length then return (short input, input.length, state)
  let data := input.take length
  let multiplier := if cb == 1 then 255 else if cb == 2 then 85 else if cb == 3 then 17 else 1
  let state := if palette then {state with palette := setAlpha state.palette data}
    else { state with
      useTransparent := true
      transparent := if gray then [data[0]!, data[1]! * multiplier % 256] ++ state.transparent.drop 2
        else data }
  let (status, used) := verifyChecksum (chunkCRC ([116,82,78,83] ++ data)) (input.drop length)
  return (status, length + used, state)

/-- Go 1.27.0, src/image/png/writer.go:169–192.
The colors are already represented in straight-alpha NRGBA. -/
def writePLTEAndTRNS (palette : List Color) : String × ChunkWriter :=
  if palette.isEmpty || palette.length > 256 then ("length", {})
  else
    let rgb := palette.flatMap (fun (r,g,b,_) => [r,g,b])
    let alpha := palette.map (fun (_,_,_,a) => a)
    let trimmed := (alpha.reverse.dropWhile (· == 255)).reverse
    let state := writeChunk {} [80,76,84,69] rgb
    ("ok", if trimmed.isEmpty then state else writeChunk state [116,82,78,83] trimmed)

/-- Go 1.27.0, src/image/png/writer.go:72–85. -/
def imageOpaque (fast : Option Bool) (alpha : List Nat) : Bool :=
  fast.getD (alpha.all (· == 65535))

theorem parsePLTE_empty (cb : Int) (depth : Nat) (input : List Nat) :
    (parsePLTE cb depth 0 input).1 = "length" := rfl
theorem parseTRNS_alphaColor (length : Nat) (input : List Nat) (state : PaletteState) :
    (parseTRNS 11 length input state).1 = "type" := rfl
theorem writePLTEAndTRNS_empty : (writePLTEAndTRNS []).1 = "length" := rfl
theorem opaque_fast (value : Bool) (alpha : List Nat) : imageOpaque (some value) alpha = value := rfl

end GoLean.Image.Png
