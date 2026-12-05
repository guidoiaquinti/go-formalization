namespace GoLean.Image.Jpeg

structure ImageGeometry where
  width : Nat
  height : Nat
  mcuX : Nat
  mcuY : Nat
  maxH : Nat
  maxV : Nat
  components : Array (Nat × Nat)

structure ImageLayout where
  width : Nat
  height : Nat
  yStride : Nat
  cStride : Nat
  yLength : Nat
  cLength : Nat
  blackStride : Nat
  blackLength : Nat
  ratio : Nat
  flex : Bool

private def ratioLayout (h v : Nat) : Option (Nat × Nat × Nat) :=
  match h, v with
  | 1, 1 => some (0, 1, 1)
  | 2, 1 => some (1, 2, 1)
  | 2, 2 => some (2, 2, 2)
  | 1, 2 => some (3, 1, 2)
  | 4, 1 => some (4, 4, 1)
  | 4, 2 => some (5, 4, 2)
  | _, _ => none

/-- Go 1.27.0 image/jpeg/scan.go:12–58. Models a fresh destination
with positive sampling factors and nonnegative dimensions. Plane contents
are initially zero; the layout records their lengths. -/
def makeImg (g : ImageGeometry) : ImageLayout :=
  let blockWidth := 8 * g.mcuX
  let blockHeight := 8 * g.mcuY
  if g.components.size = 1 then
    let w := min g.width blockWidth
    let h := min g.height blockHeight
    if w == 0 || h == 0 then ⟨0,0,0,0,0,0,0,0,0,false⟩
    else ⟨w,h,blockWidth,0,blockWidth*blockHeight,0,0,0,0,false⟩
  else
    let luma := g.components[0]!
    let cb := g.components[1]!
    let cr := g.components[2]!
    let spec := if cb != cr || luma != (g.maxH, g.maxV) then none
                else ratioLayout (g.maxH / cb.1) (g.maxV / cb.2)
    let (ratio, hDiv, vDiv) := spec.getD (0, 1, 1)
    let paddedW := blockWidth * g.maxH
    let paddedH := blockHeight * g.maxV
    let w := min g.width paddedW
    let h := min g.height paddedH
    let blackStride := if g.components.size = 4 then blockWidth * g.components[3]!.1 else 0
    let blackLength := if g.components.size = 4 then blackStride * blockHeight * g.components[3]!.2 else 0
    if w == 0 || h == 0 then ⟨0,0,0,0,0,0,blackStride,blackLength,ratio,spec.isNone⟩
    else
      let cStride := paddedW / hDiv
      ⟨w,h,paddedW,cStride,paddedW*paddedH,cStride*(paddedH/vDiv),
        blackStride,blackLength,ratio,spec.isNone⟩

theorem makeImg_gray_noBlack (g : ImageGeometry) (h : g.components.size = 1) :
    (makeImg g).blackLength = 0 := by
  simp only [makeImg, h, ite_true]
  split <;> rfl

end GoLean.Image.Jpeg
