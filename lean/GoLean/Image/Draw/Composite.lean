import GoLean.Image.Draw.Helpers

namespace GoLean.Image.Draw

abbrev Color16 := Nat × Nat × Nat × Nat
abbrev CompositeBuffer := Array Color16

private def channels (c : Color16) (f : Nat → Nat) : Color16 :=
  let (r,g,b,a) := c
  (f r,f g,f b,f a)

private def combine (dst src : Color16) (opacity : Nat) (over : Bool) : Color16 :=
  let (sr,sg,sb,sa) := src
  let (dr,dg,db,da) := dst
  let remaining := if over then 65535 - sa*opacity/65535 else 0
  let part (d s : Nat) := ((d*remaining+s*opacity) % 2^32 / 65535) % 65536
  (part dr sr,part dg sg,part db sb,part da sa)

structure CompositeImages where
  dst : CompositeBuffer
  src : CompositeBuffer
  mask : Array Nat
  stride : Nat
  intWidth : Nat
  same : Bool
  narrow : Bool
  dstBounds : Rectangle
  srcBounds : Rectangle
  maskBounds : Rectangle

private def index (stride : Nat) (bounds : Rectangle) (p : Point) : Nat :=
  (p.y-bounds.lower.y).toNat * stride + (p.x-bounds.lower.x).toNat

private def process (images : CompositeImages) (r : Rectangle) (sp mp : Point)
    (over masked : Bool) : CompositeBuffer :=
  let order := processBackward images.intWidth
    (if images.same then ImageEquality.equal else ImageEquality.distinct) r sp
  let width := (r.upper.x-r.lower.x).toNat
  let height := (r.upper.y-r.lower.y).toNat
  let coords := (List.range height).flatMap fun y => (List.range width).map fun x => (x,y)
  let positions := if order.toOption == some true then coords.reverse else coords
  positions.foldl (fun buffer (x,y) =>
    let di := index images.stride images.dstBounds (pt (r.lower.x+x) (r.lower.y+y))
    let si := index images.stride images.srcBounds (pt (sp.x+x) (sp.y+y))
    let mi := index images.stride images.maskBounds (pt (mp.x+x) (mp.y+y))
    let s := if images.same then buffer[si]! else images.src[si]!
    let a := if masked then images.mask[mi]! else 65535
    let out := combine buffer[di]! s a over
    buffer.set! di (if images.narrow then channels out (fun c => c/256*257) else out)) images.dst

/-- Go 1.27.0 image/draw/draw.go:795–931, for a clipped RGBA region.
Equivalent RGBA64At and At/RGBA pixel accessors are abstracted as a buffer. -/
def drawRGBA (images : CompositeImages) (r : Rectangle) (sp mp : Point) (over masked : Bool) :
    CompositeBuffer :=
  process images r sp mp over masked

/-- Go 1.27.0 image/draw/draw.go:116–387, on RGBA and RGBA64 storage and
the two named Porter-Duff operations. -/
def drawMask (images : CompositeImages) (r : Rectangle) (sp mp : Point) (over masked : Bool) :
    CompositeBuffer :=
  let (r,sp,mp) := clip images.intWidth r images.dstBounds images.srcBounds sp
    (if masked then some images.maskBounds else none) (some mp)
  if rectangleEmpty r then images.dst else process images r sp (mp.getD (pt 0 0)) over masked

def draw (images : CompositeImages) (r : Rectangle) (sp : Point) (over : Bool) : CompositeBuffer :=
  drawMask images r sp (pt 0 0) over false

def opDraw (over : Bool) (images : CompositeImages) (r : Rectangle) (sp : Point) : CompositeBuffer :=
  drawMask images r sp (pt 0 0) over false

/-- Unmasked output channels in premultiplied RGBA order. The Over term
uses the source alpha for all four destination channels. -/
def opaqueCompositePixel (dst src : Color16) (over : Bool) : Color16 :=
  let under := if over then 65535 - src.2.2.2 else 0
  let channel (d s : Nat) := (s * 65535 + d * under) % 4294967296 / 65535 % 65536
  (channel dst.1 src.1, channel dst.2.1 src.2.1,
    channel dst.2.2.1 src.2.2.1, channel dst.2.2.2 src.2.2.2)

private theorem combine_opaque (dst src : Color16) (over : Bool) :
    combine dst src 65535 over = opaqueCompositePixel dst src over := by
  rcases dst with ⟨dr, dg, db, da⟩
  rcases src with ⟨sr, sg, sb, sa⟩
  simp [combine, opaqueCompositePixel, Nat.add_comm]

/-- Source supplies the mask-scaled channels. Over adds the destination
weighted by the complement of the mask-scaled source alpha. Output follows
the Go uint32 numerator and uint16 channel conversions. -/
def maskedCompositePixel (dst src : Color16) (coverage : Nat) (over : Bool) : Color16 :=
  let normalized (numerator : Nat) := (numerator % 4294967296 / 65535) % 65536
  let source (s : Nat) := s * coverage
  let under := 65535 - (source src.2.2.2 / 65535)
  let out (d s : Nat) :=
    if over then normalized (source s + d * under) else normalized (source s)
  (out dst.1 src.1, out dst.2.1 src.2.1,
    out dst.2.2.1 src.2.2.1, out dst.2.2.2 src.2.2.2)

private theorem combine_masked (dst src : Color16) (coverage : Nat) (over : Bool) :
    combine dst src coverage over = maskedCompositePixel dst src coverage over := by
  rcases dst with ⟨dr, dg, db, da⟩
  rcases src with ⟨sr, sg, sb, sa⟩
  cases over <;> simp [combine, maskedCompositePixel, Nat.add_comm]

/-- Observable pixel fold for a clipped region under the modeled buffer
layout. It independently computes the linear index in each image from its
own bounds and aligned origin. An absent mask uses the opaque equation. -/
private def compositeRegion (images : CompositeImages) (r : Rectangle)
    (sp : Point) (maskOrigin : Option Point) (over : Bool) : CompositeBuffer :=
  let offsets := (List.range (r.upper.y - r.lower.y).toNat).flatMap fun y =>
    (List.range (r.upper.x - r.lower.x).toNat).map fun x => (x, y)
  let backward := images.same &&
    rectangleOverlaps r (rectangleAdd images.intWidth r (pointSub images.intWidth sp r.lower)) &&
    decide (sp.y < r.lower.y ∨ (sp.y = r.lower.y ∧ sp.x < r.lower.x))
  let ordered := if backward then offsets.reverse else offsets
  ordered.foldl (fun buffer (x, y) =>
    let dstIndex := (r.lower.y + y - images.dstBounds.lower.y).toNat * images.stride +
      (r.lower.x + x - images.dstBounds.lower.x).toNat
    let srcIndex := (sp.y + y - images.srcBounds.lower.y).toNat * images.stride +
      (sp.x + x - images.srcBounds.lower.x).toNat
    let src := (if images.same then buffer else images.src)[srcIndex]!
    let out := match maskOrigin with
      | none => opaqueCompositePixel buffer[dstIndex]! src over
      | some origin =>
        let maskIndex := (origin.y + y - images.maskBounds.lower.y).toNat * images.stride +
          (origin.x + x - images.maskBounds.lower.x).toNat
        maskedCompositePixel buffer[dstIndex]! src images.mask[maskIndex]! over
    let (rr, gg, bb, aa) := out
    let narrowChannel (c : Nat) := c / 256 * 257
    buffer.set! dstIndex (if images.narrow then
      (narrowChannel rr, narrowChannel gg, narrowChannel bb, narrowChannel aa)
      else (rr, gg, bb, aa))) images.dst

private theorem process_order (images : CompositeImages) (r : Rectangle) (sp : Point) :
    ((processBackward images.intWidth
      (if images.same then ImageEquality.equal else ImageEquality.distinct) r sp).toOption ==
        some true) =
      (images.same &&
        rectangleOverlaps r (rectangleAdd images.intWidth r (pointSub images.intWidth sp r.lower)) &&
        decide (sp.y < r.lower.y ∨ (sp.y = r.lower.y ∧ sp.x < r.lower.x))) := by
  cases images.same <;> simp [processBackward, Except.toOption]

private theorem process_composite (images : CompositeImages) (r : Rectangle)
    (sp mp : Point) (over masked : Bool) :
    process images r sp mp over masked =
      compositeRegion images r sp (if masked then some mp else none) over := by
  simp only [process, compositeRegion, process_order]
  refine congrArg (fun step => List.foldl step images.dst _) ?_
  funext buffer offset
  rcases offset with ⟨x, y⟩
  cases masked with
  | false =>
    cases images.same <;> cases images.narrow <;> simp [channels, index, pt, combine_opaque]
  | true =>
    cases images.same <;> cases images.narrow <;> simp [channels, index, pt, combine_masked]

private def opaqueRegion (images : CompositeImages) (r : Rectangle)
    (sp : Point) (over : Bool) : CompositeBuffer :=
  compositeRegion images r sp none over

private theorem process_opaque (images : CompositeImages) (r : Rectangle)
    (sp mp : Point) (over : Bool) :
    process images r sp mp over false = opaqueRegion images r sp over :=
  process_composite images r sp mp over false

/-- Both access routes use the same coordinate, coverage, and channel law
for a clipped RGBA region, including backward traversal when aliased. -/
theorem drawRGBA_composite (images : CompositeImages) (r : Rectangle) (sp mp : Point)
    (over masked : Bool) :
    drawRGBA images r sp mp over masked =
      compositeRegion images r sp (if masked then some mp else none) over :=
  process_composite images r sp mp over masked

/-- Clipping precedes compositing and aligns both origins by the same
native-width shift. The input origins are representable Go points. -/
theorem drawMask_composite (images : CompositeImages) (r : Rectangle) (sp mp : Point)
    (over masked : Bool) (sourceFits : clipSignedPoint images.intWidth sp)
    (maskFits : clipSignedPoint images.intWidth mp) :
    let sourceRegion := rectangleIntersect (rectangleIntersect r images.dstBounds)
      (rectangleAdd images.intWidth images.srcBounds (pointSub images.intWidth r.lower sp))
    let clipped := if masked then rectangleIntersect sourceRegion
      (rectangleAdd images.intWidth images.maskBounds (pointSub images.intWidth r.lower mp))
      else sourceRegion
    let shift := pointSub images.intWidth clipped.lower r.lower
    drawMask images r sp mp over masked =
      if rectangleEmpty clipped then images.dst else
        compositeRegion images clipped (pointAdd images.intWidth sp shift)
          (if masked then some (pointAdd images.intWidth mp shift) else none) over := by
  have noneMask := clip_withoutMask images.intWidth r images.dstBounds images.srcBounds sp
    (some mp) sourceFits (by intro p eq; cases eq; exact maskFits)
  have someMask := clip_withMask images.intWidth r images.dstBounds images.srcBounds
    images.maskBounds sp mp sourceFits maskFits
  cases masked <;> simp [drawMask, noneMask, someMask, process_composite]

/-- Result of the opaque operation over the clipped region. Reads from the
current destination when the source aliases it, in the overlap-safe order. -/
def opaqueComposite (images : CompositeImages) (requested : Rectangle)
    (source : Point) (over : Bool) : CompositeBuffer :=
  let (r, sp, _) := clip images.intWidth requested images.dstBounds images.srcBounds source
    none (some (pt 0 0))
  if rectangleEmpty r then images.dst else opaqueRegion images r sp over

theorem draw_opaqueComposite (images : CompositeImages) (r : Rectangle)
    (sp : Point) (over : Bool) :
    draw images r sp over = opaqueComposite images r sp over := by
  simp only [draw, drawMask, opaqueComposite, Bool.false_eq_true, ite_false, process_opaque]

theorem opDraw_opaqueComposite (over : Bool) (images : CompositeImages)
    (r : Rectangle) (sp : Point) :
    opDraw over images r sp = opaqueComposite images r sp over :=
  draw_opaqueComposite images r sp over

theorem draw_noMask (images : CompositeImages) (r : Rectangle) (sp : Point) (over : Bool) :
    draw images r sp over = drawMask images r sp (pt 0 0) over false := rfl
theorem opDraw_noMask (images : CompositeImages) (r : Rectangle) (sp : Point) (over : Bool) :
    opDraw over images r sp = draw images r sp over := rfl
theorem drawRGBA_noArea (images : CompositeImages) (r : Rectangle) (sp mp : Point)
    (over masked : Bool) (emptyY : r.upper.y = r.lower.y) :
    drawRGBA images r sp mp over masked = images.dst := by
  simp only [drawRGBA, process, emptyY, Int.sub_self, Int.toNat_zero, List.range_zero,
    List.flatMap_nil, List.reverse_nil, ite_self, List.foldl_nil]
theorem drawMask_clippedEmpty (images : CompositeImages) (r : Rectangle) (sp mp : Point)
    (over masked : Bool)
    (empty : rectangleEmpty (clip images.intWidth r images.dstBounds images.srcBounds sp
      (if masked then some images.maskBounds else none) (some mp)).1 = true) :
    drawMask images r sp mp over masked = images.dst := by
  unfold drawMask
  simp only [empty, ite_true]

end GoLean.Image.Draw
