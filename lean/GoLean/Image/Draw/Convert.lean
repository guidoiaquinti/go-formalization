import GoLean.Image.Draw.FillCopy
import GoLean.Image.Color.NRGBA
import GoLean.Image.Color.CMYKToRGB

namespace GoLean.Image.Draw

private def convert (pixels : Pixels) (dst src : Region) (w h sourceBytes : Nat)
    (pixel : Pixels → Nat → Nat → Pixels) : Pixels :=
  (List.range h).foldl (fun row y =>
    (List.range w).foldl (fun state x =>
      pixel state (atPixel dst 4 x y) (atPixel src sourceBytes x y)) row) pixels

private def atByte (pixels : Pixels) (offset : Nat) : BitVec 8 :=
  BitVec.ofNat 8 pixels[offset]!

private def nrgba (pixels : Pixels) (offset : Nat) : Nat × Nat × Nat × Nat :=
  GoLean.Image.Color.nrgbaRGBA (atByte pixels offset)
    (atByte pixels (offset+1)) (atByte pixels (offset+2)) (atByte pixels (offset+3))

/-- Go 1.27.0 image/draw/draw.go:507–542. -/
def drawNRGBAOver (pixels : Pixels) (dst src : Region) (w h : Nat) : Pixels :=
  convert pixels dst src w h 4 fun state d s =>
    let (r,g,b,a) := nrgba state s
    blend state d [r,g,b,a] a

/-- Go 1.27.0 image/draw/draw.go:544–571. -/
def drawNRGBASrc (pixels : Pixels) (dst src : Region) (w h : Nat) : Pixels :=
  convert pixels dst src w h 4 fun state d s =>
    let (r,g,b,a) := nrgba state s
    put state d [r/256,g/256,b/256,a/256]

/-- Go 1.27.0 image/draw/draw.go:573–594. -/
def drawGray (pixels : Pixels) (dst src : Region) (w h : Nat) : Pixels :=
  convert pixels dst src w h 1 fun state d s =>
    let value := state[s]!
    put state d [value,value,value,255]

/-- Go 1.27.0 image/draw/draw.go:596–617. -/
def drawCMYK (pixels : Pixels) (dst src : Region) (w h : Nat) : Pixels :=
  convert pixels dst src w h 4 fun state d s =>
    let (r,g,b) := GoLean.Image.Color.cmykToRGB (atByte state s)
      (atByte state (s+1)) (atByte state (s+2)) (atByte state (s+3))
    put state d [r.toNat,g.toNat,b.toNat,255]

private def storeOpaque (pixels : Pixels) (offset : Nat) (rgb : Nat × Nat × Nat) : Pixels :=
  let (r, g, b) := rgb
  (((pixels.set! offset r).set! (offset + 1) g).set! (offset + 2) b).set! (offset + 3) 255

private theorem put_opaque (pixels : Pixels) (offset r g b : Nat) :
    put pixels offset [r, g, b, 255] = storeOpaque pixels offset (r, g, b) := rfl

/-- Visit all row/column coordinates and write exactly four channels per
pixel at the destination byte offset. Each source row uses its own stride. -/
private def stridedRegion (pixels : Pixels) (dst src : Region) (w h sourceBytes : Nat)
    (pixel : Pixels → Nat → Nat → Pixels) : Pixels :=
  let coords := (List.range h).flatMap fun y => (List.range w).map fun x => (x, y)
  coords.foldl (fun buffer (x, y) =>
    let source := src.offset + y * src.stride + x * sourceBytes
    let dest := dst.offset + y * dst.stride + x * 4
    pixel buffer dest source) pixels

private def conversionRegion (pixels : Pixels) (dst src : Region) (w h sourceBytes : Nat)
    (rgb : Pixels → Nat → Nat × Nat × Nat) : Pixels :=
  stridedRegion pixels dst src w h sourceBytes fun buffer dest source =>
    storeOpaque buffer dest (rgb buffer source)

private theorem convert_eq_stridedRegion (pixels : Pixels) (dst src : Region)
    (w h sourceBytes : Nat) (pixel : Pixels → Nat → Nat → Pixels) :
    convert pixels dst src w h sourceBytes pixel =
      stridedRegion pixels dst src w h sourceBytes pixel := by
  simp only [convert, stridedRegion, List.foldl_flatMap, List.foldl_map,
    atPixel, Nat.mul_comm]

private def premultipliedPixel (pixels : Pixels) (offset : Nat) : Nat × Nat × Nat × Nat :=
  let alpha := pixels[offset + 3]! % 256
  let channel (c : Nat) :=
    let product := c % 256 * alpha
    product + 2 * product / 255
  (channel pixels[offset]!, channel pixels[offset + 1]!, channel pixels[offset + 2]!,
    alpha * 257)

private theorem nrgba_eq_premultipliedPixel (pixels : Pixels) (source : Nat) :
    nrgba pixels source = premultipliedPixel pixels source := by
  simp only [nrgba, GoLean.Image.Color.nrgbaRGBA_spec, premultipliedPixel, atByte,
    BitVec.toNat_ofNat]

private def srcPixel (pixels : Pixels) (dest source : Nat) : Pixels :=
  let (r,g,b,a) := premultipliedPixel pixels source
  replaceWindow pixels dest [r / 256, g / 256, b / 256, a / 256]

private def overChannel (old premultiplied alpha : Nat) : Nat :=
  ((257 * old * (65535 - alpha) / 65535 + premultiplied) / 256) % 256

private def overPixel (pixels : Pixels) (dest source : Nat) : Pixels :=
  let (r,g,b,a) := premultipliedPixel pixels source
  replaceWindow pixels dest
    [overChannel pixels[dest]! r a, overChannel pixels[dest + 1]! g a,
     overChannel pixels[dest + 2]! b a, overChannel pixels[dest + 3]! a a]

private theorem blend_eq_overChannels (pixels : Pixels) (dest r g b a : Nat) :
    blend pixels dest [r,g,b,a] a = replaceWindow pixels dest
      [overChannel pixels[dest]! r a, overChannel pixels[dest + 1]! g a,
       overChannel pixels[dest + 2]! b a, overChannel pixels[dest + 3]! a a] := by
  have factor (old : Nat) : old * ((65535 - a) * 257) = 257 * old * (65535 - a) := by
    ac_rfl
  simp only [blend, put_eq_window, List.zipIdx_cons', List.zipIdx_nil,
    List.map_cons, List.map_nil, Prod.map_fst, Prod.map_snd, id_eq, Nat.add_zero]
  have channel_eq (old value : Nat) :
      ((old * ((65535 - a) * 257) / 65535 + value) / 256) % 256 =
        overChannel old value a := by
    unfold overChannel
    rw [factor]
  congr 1
  apply List.ext_getElem (by rfl)
  intro i hi _
  change i < 4 at hi
  have indices : i = 0 ∨ i = 1 ∨ i = 2 ∨ i = 3 := by omega
  rcases indices with rfl | rfl | rfl | rfl <;> exact channel_eq _ _

/-- Every aligned coordinate gets the high bytes of the independently
premultiplied source channels. The four-byte replacement preserves padding. -/
theorem drawNRGBASrc_region (pixels : Pixels) (dst src : Region) (w h : Nat) :
    drawNRGBASrc pixels dst src w h = stridedRegion pixels dst src w h 4 srcPixel := by
  simp only [drawNRGBASrc, convert_eq_stridedRegion, nrgba_eq_premultipliedPixel,
    put_eq_window]
  rfl

/-- Every aligned coordinate blends all four destination channels with
the independently premultiplied source before narrowing to bytes. -/
theorem drawNRGBAOver_region (pixels : Pixels) (dst src : Region) (w h : Nat) :
    drawNRGBAOver pixels dst src w h = stridedRegion pixels dst src w h 4 overPixel := by
  simp only [drawNRGBAOver, convert_eq_stridedRegion, nrgba_eq_premultipliedPixel,
    blend_eq_overChannels]
  rfl

private def grayPixel (pixels : Pixels) (offset : Nat) : Nat × Nat × Nat :=
  let intensity := pixels[offset]!
  (intensity, intensity, intensity)

/-- In the byte domain, a channel is the truncated rational product of
the remaining ink and black intensities. -/
private def cmykPixel (pixels : Pixels) (offset : Nat) : Nat × Nat × Nat :=
  let black := 255 - pixels[offset + 3]! % 256
  let scaled (ink : Nat) := 257 * (255 - ink % 256) * black / 65280
  (scaled pixels[offset]!, scaled pixels[offset + 1]!, scaled pixels[offset + 2]!)

private theorem cmyk_opaque (pixels : Pixels) (dest source : Nat) :
    (let (r, g, b) := GoLean.Image.Color.cmykToRGB (atByte pixels source)
      (atByte pixels (source + 1)) (atByte pixels (source + 2)) (atByte pixels (source + 3))
     put pixels dest [r.toNat, g.toNat, b.toNat, 255]) =
      storeOpaque pixels dest (cmykPixel pixels source) := by
  have formula := GoLean.Image.Color.cmykToRGB_spec (atByte pixels source)
    (atByte pixels (source + 1)) (atByte pixels (source + 2)) (atByte pixels (source + 3))
  generalize result : GoLean.Image.Color.cmykToRGB (atByte pixels source)
    (atByte pixels (source + 1)) (atByte pixels (source + 2)) (atByte pixels (source + 3)) = rgb at formula ⊢
  rcases rgb with ⟨r, g, b⟩
  have exactRGB : (r.toNat, g.toNat, b.toNat) = cmykPixel pixels source := by
    simpa [atByte, cmykPixel] using formula
  rw [← exactRGB]
  exact put_opaque pixels dest r.toNat g.toNat b.toNat

theorem drawGray_region (pixels : Pixels) (dst src : Region) (w h : Nat) :
    drawGray pixels dst src w h = conversionRegion pixels dst src w h 1 grayPixel := by
  simp [drawGray, convert, conversionRegion, stridedRegion, List.foldl_flatMap, List.foldl_map,
    atPixel, grayPixel, put_opaque, Nat.mul_comm]

theorem drawCMYK_region (pixels : Pixels) (dst src : Region) (w h : Nat) :
    drawCMYK pixels dst src w h = conversionRegion pixels dst src w h 4 cmykPixel := by
  simp only [drawCMYK, convert, conversionRegion, stridedRegion, List.foldl_flatMap, List.foldl_map]
  refine congrArg (fun step => List.foldl step pixels (List.range h)) ?_
  funext row y
  refine congrArg (fun step => List.foldl step row (List.range w)) ?_
  funext state x
  simpa only [atPixel, Nat.mul_comm] using
    cmyk_opaque state (atPixel dst 4 x y) (atPixel src 4 x y)

private def d : Region := ⟨0,4,0,0⟩
private def s : Region := ⟨4,4,0,0⟩

theorem drawNRGBAOver_transparent :
    drawNRGBAOver #[1,2,3,4,255,255,255,0] d s 1 1 = #[1,2,3,4,255,255,255,0] := rfl
theorem drawNRGBASrc_transparent :
    drawNRGBASrc #[1,2,3,4,255,255,255,0] d s 1 1 = #[0,0,0,0,255,255,255,0] := rfl
theorem drawGray_gray :
    drawGray #[1,2,3,4,127] d s 1 1 = #[127,127,127,255,127] := rfl
theorem drawCMYK_black :
    drawCMYK #[1,2,3,4,0,0,0,255] d s 1 1 = #[0,0,0,255,0,0,0,255] := rfl

end GoLean.Image.Draw
