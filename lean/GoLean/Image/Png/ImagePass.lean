import GoLean.Image.Png.ScanlineFilter
import GoLean.Image.Png.IHDR

namespace GoLean.Image.Png

structure PassGeometry where
  xFactor : Nat
  yFactor : Nat
  xOffset : Nat
  yOffset : Nat
  deriving Inhabited

def adam7 : Array PassGeometry :=
  #[⟨8,8,0,0⟩,⟨8,8,4,0⟩,⟨4,8,0,4⟩,⟨4,4,2,0⟩,⟨2,4,0,2⟩,⟨2,2,1,0⟩,⟨1,2,0,1⟩]

structure ImagePass where
  width : Nat
  height : Nat
  pixelBytes : Nat
  layout : String
  pixels : Array Nat
  paletteSize : Nat

def layout (cb : Nat) (transparent : Bool) : String × Nat :=
  if cbPaletted cb then ("p",1)
  else if cb ≤ 4 then if transparent then ("n",4) else ("g",1)
  else if cb == 5 || cb == 11 then ("n",4)
  else if cb == 6 then if transparent then ("n",4) else ("r",4)
  else if cb == 12 then if transparent then ("n16",8) else ("g16",2)
  else if cb == 14 then if transparent then ("n16",8) else ("r16",8)
  else ("n16",8)

def bitsPerPixel (cb depth : Nat) : Nat :=
  if cb ≤ 4 || cbPaletted cb then depth
  else if cb == 5 || cb == 12 then 16
  else if cb == 6 then 24
  else if cb == 11 || cb == 13 then 32
  else if cb == 14 then 48 else 64

private def reconstruct (method bpp : Nat) (current previous : Array Nat) : Array Nat :=
  if method == 4 then filterPaeth current previous bpp
  else (List.range current.size).foldl (fun row i =>
    let left := if i < bpp then 0 else row[i-bpp]!
    let up := previous[i]!
    let prediction := match method with
      | 1 => left | 2 => up | 3 => (left + up) / 2 | _ => 0
    row.set! i ((row[i]! + prediction) % 256)) current

private def unpack (row : Array Nat) (depth x : Nat) : Nat :=
  (row[x*depth/8]! >>> (8 - depth - (x*depth % 8))) % 2^depth

private def pixel (cb depth x : Nat) (transparent : Option (List Nat)) (row : Array Nat) : List Nat :=
  let key := transparent.getD []
  if cbPaletted cb then [unpack row depth x]
  else if cb ≤ 4 then
    let value := unpack row depth x * (255 / (2^depth - 1))
    if transparent.isSome then [value,value,value,if value == key[1]! then 0 else 255]
    else [value]
  else if cb == 5 then
    let y := row[2*x]!
    [y,y,y,row[2*x+1]!]
  else if cb == 6 then
    let rgb := (row.extract (3*x) (3*x+3)).toList
    let tr := [key[1]!,key[3]!,key[5]!]
    rgb ++ [if transparent.isSome && rgb == tr then 0 else 255]
  else if cb == 11 then (row.extract (4*x) (4*x+4)).toList
  else if cb == 12 then
    let value := (row.extract (2*x) (2*x+2)).toList
    if transparent.isSome then
      value ++ value ++ value ++ (if value == key.take 2 then [0,0] else [255,255])
    else value
  else if cb == 13 then
    let value := (row.extract (4*x) (4*x+2)).toList
    value ++ value ++ value ++ (row.extract (4*x+2) (4*x+4)).toList
  else if cb == 14 then
    let value := (row.extract (6*x) (6*x+6)).toList
    value ++ (if transparent.isSome && value == key then [0,0] else [255,255])
  else (row.extract (8*x) (8*x+8)).toList

private def readRows (cb depth width rowSize bpp : Nat) (transparent : Option (List Nat))
    (previous : Array Nat) (input : List Nat) (pixels : Array Nat) :
    Nat → Except String (Array Nat) × List Nat
  | 0 => (.ok pixels, input)
  | fuel + 1 =>
    if input.length < rowSize + 1 then (.error "not enough", [])
    else
      let method := input.headD 0
      let remaining := input.drop (rowSize + 1)
      if method > 4 then (.error "filter", remaining)
      else
        let current := reconstruct method bpp (input.drop 1 |>.take rowSize |>.toArray) previous
        let row := (List.range width).flatMap (fun x => pixel cb depth x transparent current)
        readRows cb depth width rowSize bpp transparent current remaining (pixels ++ row.toArray) fuel

/-- Go 1.27.0, src/image/png/reader.go:411–785.
The supplied bytes are the decompressed scanlines. -/
def readImagePass (width height cb depth pass : Nat) (interlaced allocateOnly : Bool)
    (transparent : Option (List Nat)) (paletteSize : Nat) (input : List Nat) :
    Except String (Option ImagePass) × List Nat :=
  let geometry := adam7[pass]!
  let usePass := interlaced && !allocateOnly
  let w := if usePass then (width + geometry.xFactor - 1 - geometry.xOffset) / geometry.xFactor else width
  let h := if usePass then (height + geometry.yFactor - 1 - geometry.yOffset) / geometry.yFactor else height
  let (name, pixelBytes) := layout cb transparent.isSome
  if usePass && (w == 0 || h == 0) then (.ok none, input)
  else if allocateOnly then
    (.ok (some ⟨w,h,pixelBytes,name,Array.replicate (w*h*pixelBytes) 0,paletteSize⟩), input)
  else
    let bits := bitsPerPixel cb depth
    let rowSize := (bits*w+7)/8
    let (result, remaining) := readRows cb depth w rowSize ((bits+7)/8)
      transparent (Array.replicate rowSize 0) input #[] h
    (result.map (fun pixels =>
      let entries := if cbPaletted cb then pixels.foldl (fun n i => max n (i+1)) paletteSize else 0
      some ⟨w,h,pixelBytes,name,pixels,entries⟩), remaining)

/-- Go 1.27.0, src/image/png/reader.go:788–852 for matching types
and contiguous zero-origin source and destination images. -/
def mergePassInto (dst src : ImagePass) (pass : Nat) : ImagePass :=
  let geom := adam7[pass]!
  let bpp := dst.pixelBytes
  let pixels := (List.range src.height).foldl (fun acc y =>
    (List.range src.width).foldl (fun acc x =>
      let d := ((y*geom.yFactor + geom.yOffset)*dst.width + x*geom.xFactor + geom.xOffset)*bpp
      let s := (y*src.width+x)*bpp
      (List.range bpp).foldl (fun acc c => acc.set! (d+c) src.pixels[s+c]!) acc) acc) dst.pixels
  {dst with pixels, paletteSize := max dst.paletteSize src.paletteSize}

theorem mergePassInto_empty (dst src : ImagePass) (pass : Nat) (empty : src.height = 0) :
    (mergePassInto dst src pass).pixels = dst.pixels := by simp [mergePassInto, empty]

theorem readImagePass_allocateDoesNotConsume (w h cb depth pass palette : Nat)
    (interlaced : Bool) (transparent : Option (List Nat)) (input : List Nat) :
    (readImagePass w h cb depth pass interlaced true transparent palette input).2 = input := by
  simp [readImagePass]

end GoLean.Image.Png
