import GoLean.Image.Png.Palette
import GoLean.Image.Png.ScanlineFilter
import GoLean.Image.Png.ImagePass

namespace GoLean.Image.Png

structure EncodeImage where
  width : Nat
  height : Nat
  layout : Nat
  pixels : List Nat
  palette : List Color := []

private def strideBytes (layout : Nat) : Nat :=
  match layout with | 1 => 2 | 2 => 4 | 3 => 8 | _ => 1

private def pixels (image : EncodeImage) : List (List Nat) :=
  let stride := strideBytes image.layout
  (List.range (image.width * image.height)).map fun i =>
    (image.pixels.drop (i*stride)).take stride

private def choose (image : EncodeImage) : Nat :=
  match image.layout with
  | 0 => 4
  | 1 => 12
  | 2 => if (pixels image).all (fun p => p[3]! == 255) then 6 else 11
  | 3 => if (pixels image).all (fun p => p[6]! == 255 && p[7]! == 255) then 14 else 15
  | _ =>
    let length := image.palette.length
    if length ≤ 2 then 7 else if length ≤ 4 then 8 else if length ≤ 16 then 9 else 10

private def depth (cb : Nat) : Nat :=
  match cb with | 7 => 1 | 8 => 2 | 9 => 4 | 12 | 14 | 15 => 16 | _ => 8

private def pack (indices : List Nat) (size : Nat) : List Nat :=
  let perByte := 8 / size
  (List.range ((indices.length + perByte - 1) / perByte)).map fun i =>
    (List.range perByte).foldl (fun word j =>
      word ||| ((indices[i*perByte+j]?.getD 0) <<< (8-size*(j+1)))) 0

/-- Go 1.27.0, src/image/png/writer.go:298–545.
The row stream is observed before compression. Source images are Gray,
Gray16, NRGBA, NRGBA64 or Paletted. -/
def writeImage (image : EncodeImage) (cb : Nat) (level : Int) : List Nat :=
  let raw := pixels image
  let size := depth cb
  let (_, rows) := (List.range image.height).foldl (fun (previous, rows) y =>
    let row := (raw.drop (y*image.width)).take image.width
    let bytes := if cbPaletted cb then pack (row.map fun p => p.headD 0) size
      else row.flatMap (fun p => if cb == 6 then p.take 3 else if cb == 14 then p.take 6 else p)
    let current := bytes.toArray
    let prior := if previous.isEmpty then Array.replicate current.size 0 else previous
    let (method, selected) := if level == 0 || cbPaletted cb then (0, current)
      else
        let (method, candidates) := filter current prior (bitsPerPixel cb size / 8)
        (method, candidates[method]!)
    (current, rows ++ method :: selected.toList)) ((#[] : Array Nat), [])
  rows

structure EncodedPNG where
  metadata : List Nat
  pixels : List Nat
  ending : List Nat
  deriving Inhabited

/-- Go 1.27.0, src/image/png/writer.go:547–563.
The compressed IDAT payload is represented by its decompressed row stream;
the native check verifies IDAT framing and CRCs before comparison. -/
def writeIDATs (image : EncodeImage) (cb : Nat) (level : Int) : List Nat :=
  writeImage image cb (levelToZlib level)

/-- Go 1.27.0, src/image/png/writer.go:598–672. -/
def encoderEncode (image : EncodeImage) (level : Int) : Except String EncodedPNG :=
  if image.width == 0 || image.height == 0 || image.width ≥ 2^32 || image.height ≥ 2^32 then
    .error "size"
  else
    let cb := choose image
    let initial := pngSignature ++ (writeIHDR image.width image.height cb).bytes
    let (err, palette) := if cbPaletted cb then writePLTEAndTRNS image.palette else ("ok", {})
    if err != "ok" then .error err
    else .ok ⟨initial ++ palette.bytes, writeIDATs image cb level, (writeIEND {}).bytes⟩

def encode (image : EncodeImage) : Except String EncodedPNG := encoderEncode image 0

theorem writeImage_empty (image : EncodeImage) (cb : Nat) (level : Int)
    (empty : image.height = 0) : writeImage image cb level = [] := by simp [writeImage, empty]
theorem writeIDATs_empty (image : EncodeImage) (cb : Nat) (level : Int)
    (empty : image.height = 0) : writeIDATs image cb level = [] := by
  simp [writeIDATs, writeImage_empty image cb _ empty]
theorem encoderEncode_empty (image : EncodeImage) (level : Int) (empty : image.width = 0) :
    encoderEncode image level = .error "size" := by simp [encoderEncode, empty]
theorem encode_empty (image : EncodeImage) (empty : image.width = 0) :
    encode image = .error "size" := by simp [encode, encoderEncode_empty image 0 empty]

end GoLean.Image.Png
