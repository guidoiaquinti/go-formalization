import GoLean.Image.Jpeg.ReconstructBlock

namespace GoLean.Image.Jpeg

structure ProgressiveComponent where
  h : Nat
  v : Nat
  stride : Nat
  expandH : Nat
  expandV : Nat
  quant : Array (BitVec 32)
  blocks : Option (Array (Array (BitVec 32)))

structure ProgressivePatch where
  component : Nat
  coefficientIndex : Nat
  patch : ReconstructedBlock

/-- Go 1.27.0 image/jpeg/scan.go:452–474. A returned patch represents
the coefficient mutation and plane write of one reconstructBlock call.
The supplied component arrays and strides are valid for the frame. -/
def reconstructProgressiveImage (width height maxH maxV : Nat)
    (components : List ProgressiveComponent) : List ProgressivePatch :=
  let mxx := (width + 8*maxH - 1) / (8*maxH)
  components.zipIdx.flatMap fun (c,i) =>
    match c.blocks with
    | none => []
    | some blocks =>
      let h := 8*maxH / c.h
      let v := 8*maxV / c.v
      let nx := (width+h-1)/h
      let ny := (height+v-1)/v
      (List.range ny).flatMap fun by_ =>
        (List.range nx).map fun bx =>
          let index := by_ * (mxx*c.h) + bx
          let patch := reconstructBlock blocks[index]! c.quant ⟨bx,by_,c.stride,c.expandH,c.expandV⟩
          ⟨i,index,patch⟩

theorem reconstructProgressiveImage_noComponents (w h mh mv : Nat) :
    reconstructProgressiveImage w h mh mv [] = [] := rfl

theorem reconstructProgressiveImage_noCoefficients
    (w h mh mv : Nat) (c : ProgressiveComponent) (empty : c.blocks = none) :
    reconstructProgressiveImage w h mh mv [c] = [] := by
  simp [reconstructProgressiveImage, empty]

end GoLean.Image.Jpeg
