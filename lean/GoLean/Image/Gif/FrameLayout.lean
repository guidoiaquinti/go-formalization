import GoLean.Image.Gif.BlockReader

namespace GoLean.Image.Gif

structure FrameBounds where
  left : Nat
  top : Nat
  width : Nat
  height : Nat

/-- Go 1.27.0, src/image/gif/reader.go:490–523.
The result includes the image fields byte even on bounds failure. -/
def newImageFromDescriptor (screenWidth screenHeight : Nat) (input : List Nat) :
    Except String FrameBounds × Option Nat × List Nat :=
  let (bytes, err, next) := readFull input 9
  if err != "ok" then (.error "short", none, next)
  else
    let word := fun i : Nat => bytes[i]! + 256 * bytes[i + 1]!
    let bounds : FrameBounds := ⟨word 0, word 2, word 4, word 6⟩
    let fits := bounds.left + bounds.width ≤ screenWidth && bounds.top + bounds.height ≤ screenHeight
    (if fits then .ok bounds else .error "bounds", some bytes[8]!, next)

private def scanRows (height start skip : Nat) : List Nat :=
  (List.range height).filter (fun row => row ≥ start && (row - start) % skip == 0)

/-- Go 1.27.0, src/image/gif/reader.go:543–563.
Input pixels have a contiguous row-major layout in interlace-pass order. -/
def uninterlace (width height : Nat) (input : Array Nat) : Array Nat :=
  let order := [(0, 8), (4, 8), (2, 4), (1, 2)].flatMap (fun (start, skip) => scanRows height start skip)
  order.zipIdx.foldl (fun pixels (row, inputRow) =>
    (List.range width).foldl (fun pixels col =>
      pixels.set! (row * width + col) input[inputRow * width + col]!) pixels)
    (Array.replicate (width * height) 0)

theorem newImageFromDescriptor_empty (width height : Nat) :
    (newImageFromDescriptor width height []).1 = .error "short" := rfl
theorem uninterlace_fiveRows : uninterlace 1 5 #[0, 4, 2, 1, 3] = #[0, 1, 2, 3, 4] := by decide

end GoLean.Image.Gif
