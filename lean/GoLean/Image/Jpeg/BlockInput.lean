import GoLean.Image.Color.RGBToYCbCr

namespace GoLean.Image.Jpeg

/-- Go 1.27.0, src/image/jpeg/writer.go:16–21.
The divisor is positive. Additions and negation wrap as int32. -/
def div (a b : Int) : Int :=
  let word := BitVec.ofInt 32 a
  let half := BitVec.ofInt 32 (b / 2)
  if word.toInt ≥ 0 then (word + half).toInt.tdiv b
  else (BitVec.ofInt 32 (-((-word + half).toInt.tdiv b))).toInt

structure BlockGeometry where
  width : Nat
  height : Nat
  startX : Nat
  startY : Nat

private def coordinates (geometry : BlockGeometry) : List (Nat × Nat) :=
  (List.range 8).flatMap fun y =>
    (List.range 8).map fun x =>
      (min (geometry.width - 1) (geometry.startX + x),
       min (geometry.height - 1) (geometry.startY + y))

/-- Go 1.27.0, src/image/jpeg/writer.go:406–417.
Pixels are already projected to grayscale bytes. -/
def grayToY (geometry : BlockGeometry) (pixels : Array Nat) : List Nat :=
  (coordinates geometry).map fun (x,y) => pixels[y*geometry.width+x]!

abbrev RGB := Nat × Nat × Nat

private def blockColors (geometry : BlockGeometry) (pixel : Nat → Nat → RGB) : List RGB :=
  (coordinates geometry).map fun (x,y) =>
    let (r,g,b) := pixel x y
    let (yy, cb, cr) := GoLean.Image.Color.rgbToYCbCr (BitVec.ofNat 8 r) (BitVec.ofNat 8 g) (BitVec.ofNat 8 b)
    (yy.toNat, cb.toNat, cr.toNat)

/-- Go 1.27.0, src/image/jpeg/writer.go:390–404.
The image supplies the upper bytes of the channels returned by RGBA(). -/
def toYCbCr (geometry : BlockGeometry) (pixel : Nat → Nat → RGB) : List RGB :=
  blockColors geometry pixel

/-- Go 1.27.0, src/image/jpeg/writer.go:420–442. -/
def rgbaToYCbCr (geometry : BlockGeometry) (stride : Nat) (pixels : Array Nat) : List RGB :=
  blockColors geometry fun x y =>
    let i := y*stride+4*x
    (pixels[i]!, pixels[i+1]!, pixels[i+2]!)

/-- Go 1.27.0, src/image/jpeg/writer.go:445–465.
Sampling factors describe the chroma subsampling and origin accounts
for odd-aligned image bounds. -/
def yCbCrToYCbCr (geometry : BlockGeometry) (originX originY factorX factorY cstride : Nat)
    (yPlane cbPlane crPlane : Array Nat) : List RGB :=
  (coordinates geometry).map fun (x,y) =>
    let yi := y*geometry.width+x
    let ci := ((originY+y)/factorY-originY/factorY)*cstride + (originX+x)/factorX-originX/factorX
    (yPlane[yi]!, cbPlane[ci]!, crPlane[ci]!)

/-- Go 1.27.0, src/image/jpeg/writer.go:470–481.
The four inputs are 8×8 quadrants of a 16×16 plane. -/
def scale (blocks : Array (Array Nat)) : List Nat :=
  (List.range 64).map fun i =>
    let x := i % 8
    let y := i / 8
    let source := blocks[(y/4)*2+x/4]!
    let start := 16*(y%4)+2*(x%4)
    (source[start]! + source[start+1]! + source[start+8]! + source[start+9]! + 2) / 4

theorem div_minInt_one : div (-2147483648) 1 = -2147483648 := by decide

theorem grayToY_singleton (x y value : Nat) :
    grayToY ⟨1,1,x,y⟩ #[value] = List.replicate 64 value := by
  simp [grayToY, coordinates]
  rfl

theorem rgbaToYCbCr_projection (geometry : BlockGeometry) (stride : Nat) (pixels : Array Nat) :
    rgbaToYCbCr geometry stride pixels = toYCbCr geometry (fun x y =>
      let i := y*stride+4*x
      (pixels[i]!, pixels[i+1]!, pixels[i+2]!)) := rfl

theorem yCbCrToYCbCr_singleton :
    yCbCrToYCbCr ⟨1,1,0,0⟩ 3 5 2 2 1 #[4] #[5] #[6] = List.replicate 64 (4,5,6) := rfl

theorem scale_length (blocks : Array (Array Nat)) : (scale blocks).length = 64 := by
  simp [scale]

end GoLean.Image.Jpeg
