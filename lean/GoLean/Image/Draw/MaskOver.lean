import GoLean.Image.Draw.FillCopy

namespace GoLean.Image.Draw

private def blendMasked (pixels : Pixels) (dst : Nat) (source : List Nat)
    (alpha mask : Nat) : Pixels :=
  let remaining := (65535 - alpha*mask/65535)*257
  let values := source.zipIdx |>.map fun (s,i) =>
    (((pixels[dst+i]! * remaining + s*mask) % 2^32) / 65535 / 256) % 256
  put pixels dst values

private def backward (dst src : Region) (w h : Nat) : Bool :=
  dst.x < src.x+w && src.x < dst.x+w && dst.y < src.y+h && src.y < dst.y+h &&
    (src.y < dst.y || (src.y == dst.y && src.x < dst.x))

private def indices (n : Nat) (reverse : Bool) : List Nat :=
  if reverse then (List.range n).reverse else List.range n

private def overWith (pixels : Pixels) (dst mask : Region) (w h : Nat)
    (reverse skip : Bool) (source : Pixels → Nat → Nat → List Nat × Nat) : Pixels :=
  (indices h reverse).foldl (fun row y =>
    (indices w reverse).foldl (fun state x =>
      let opacity := state[atPixel mask 1 x y]!
      if skip && opacity = 0 then state
      else
        let (channels, alpha) := source state x y
        blendMasked state (atPixel dst 4 x y) channels alpha (opacity*257)) row) pixels

/-- Go 1.27.0 image/draw/draw.go:617–643. -/
def drawGlyphOver (pixels : Pixels) (dst mask : Region) (w h : Nat)
    (r g b a : Nat) : Pixels :=
  overWith pixels dst mask w h false true (fun _ _ _ => ([r,g,b,a],a))

private def graySample (src : Region) (state : Pixels) (x y : Nat) : List Nat × Nat :=
  let gray := state[atPixel src 1 x y]! * 257
  ([gray,gray,gray,65535],65535)

/-- Go 1.27.0 image/draw/draw.go:645–693. -/
def drawGrayMaskOver (pixels : Pixels) (dst src mask : Region) (w h : Nat) : Pixels :=
  overWith pixels dst mask w h (backward dst src w h) false (fun state x y => graySample src state x y)

/-- Go 1.27.0 image/draw/draw.go:695–747. -/
def drawRGBAMaskOver (pixels : Pixels) (dst src mask : Region) (w h : Nat)
    (same : Bool) : Pixels :=
  overWith pixels dst mask w h (same && backward dst src w h) false fun state x y =>
    let offset := atPixel src 4 x y
    ((List.range 4).map (fun i => state[offset+i]! * 257), state[offset+3]! * 257)

/-- Go 1.27.0 image/draw/draw.go:749–794. The callback represents RGBA64At. -/
def drawRGBA64ImageMaskOver (pixels : Pixels) (dst src mask : Region) (w h : Nat)
    (same : Bool) (sample : Pixels → Nat → Nat → List Nat × Nat) : Pixels :=
  overWith pixels dst mask w h (same && backward dst src w h) false sample

/-- The order is determined by the intersection of the two rectangles and the
relative position of their upper left corners. Distinct buffers need no reversal. -/
private def reverseRegion (dst src : Region) (w h : Nat) (same : Bool) : Bool :=
  same && decide (
    max dst.x src.x < min (dst.x + w) (src.x + w) ∧
    max dst.y src.y < min (dst.y + h) (src.y + h) ∧
    (src.y < dst.y ∨ (src.y = dst.y ∧ src.x < dst.x)))

private theorem backward_eq_reverseRegion (dst src : Region) (w h : Nat) (same : Bool)
    (hw : 0 < w) (hh : 0 < h) :
    (same && backward dst src w h) = reverseRegion dst src w h same := by
  cases same
  · rfl
  · rw [Bool.eq_iff_iff]
    simp [backward, reverseRegion, Nat.max_lt]
    omega

private def stridedCoordinates (w h : Nat) (reverse : Bool) : List (Nat × Nat) :=
  let rows := if reverse then (List.range h).reverse else List.range h
  let columns := if reverse then (List.range w).reverse else List.range w
  rows.flatMap (fun y => columns.map (fun x => (x, y)))

private def expectedMaskedPixel (state : Pixels) (dstOffset maskOffset : Nat)
    (r g b a : Nat) : Pixels :=
  let mask := 257 * state[maskOffset]!
  let complement := 65535 - (a * mask / 65535)
  let channel (old value : Nat) :=
    ((257 * old * complement + value * mask) % 4294967296 / 65535 / 256) % 256
  replaceWindow state dstOffset
    [channel state[dstOffset]! r, channel state[dstOffset + 1]! g,
     channel state[dstOffset + 2]! b, channel state[dstOffset + 3]! a]

private theorem blendMasked_four (state : Pixels) (dstOffset maskOffset r g b a : Nat) :
    blendMasked state dstOffset [r,g,b,a] a (state[maskOffset]! * 257) =
      expectedMaskedPixel state dstOffset maskOffset r g b a := by
  simp only [blendMasked, expectedMaskedPixel, put_eq_window, List.zipIdx_cons', List.zipIdx_nil,
    List.map_cons, List.map_nil, Nat.add_zero, Prod.map_fst, Prod.map_snd, id_eq]
  congr 1 <;> ac_rfl

private theorem overWith_coordinates (pixels : Pixels) (dst mask : Region) (w h : Nat)
    (reverse skip : Bool) (sample : Pixels → Nat → Nat → Nat × Nat × Nat × Nat) :
    overWith pixels dst mask w h reverse skip
      (fun p x y =>
        let (r,g,b,a) := sample p x y
        ([r,g,b,a],a)) =
      (stridedCoordinates w h reverse).foldl (fun state (x,y) =>
        let maskOffset := mask.offset + mask.stride*y + x
        if skip && state[maskOffset]! = 0 then state
        else
          let (r,g,b,a) := sample state x y
          expectedMaskedPixel state (dst.offset + dst.stride*y + 4*x) maskOffset r g b a)
        pixels := by
  simp only [overWith, stridedCoordinates, indices, List.foldl_flatMap, List.foldl_map,
    atPixel, Nat.one_mul, blendMasked_four]

/-- Every glyph pixel uses the same source channels. Its own mask byte decides
whether to leave the buffer untouched or blend at the strided destination. -/
theorem drawGlyphOver_strided (pixels : Pixels) (dst mask : Region) (w h r g b a : Nat) :
    drawGlyphOver pixels dst mask w h r g b a =
      (stridedCoordinates w h false).foldl (fun state (x,y) =>
        let maskOffset := mask.offset + mask.stride*y + x
        if state[maskOffset]! = 0 then state
        else expectedMaskedPixel state (dst.offset + dst.stride*y + 4*x)
          maskOffset r g b a) pixels := by
  simpa [drawGlyphOver] using
    overWith_coordinates pixels dst mask w h false true (fun _ _ _ => (r,g,b,a))

private theorem graySample_channels (src : Region) (state : Pixels) (x y : Nat) :
    graySample src state x y =
      let gray := 257 * state[src.offset + src.stride*y + x]!
      ([gray,gray,gray,65535],65535) := by
  simp [graySample, atPixel, Nat.mul_comm 257]

/-- Each coordinate reads the full gray byte from its independent source stride,
widens it for all three color channels, and blends with opaque source alpha. -/
theorem drawGrayMaskOver_strided (pixels : Pixels) (dst src mask : Region) (w h : Nat)
    (hw : 0 < w) (hh : 0 < h) :
    drawGrayMaskOver pixels dst src mask w h =
      (stridedCoordinates w h (reverseRegion dst src w h true)).foldl (fun state (x,y) =>
        let gray := 257 * state[src.offset + src.stride*y + x]!
        expectedMaskedPixel state (dst.offset + dst.stride*y + 4*x)
          (mask.offset + mask.stride*y + x) gray gray gray 65535) pixels := by
  have order := backward_eq_reverseRegion dst src w h true hw hh
  simp only [Bool.true_and] at order
  rw [drawGrayMaskOver, order]
  simp only [graySample_channels]
  simpa only [Bool.false_and, Bool.false_eq_true, ↓reduceIte] using
    overWith_coordinates pixels dst mask w h _ false (fun state x y =>
      let gray := 257 * state[src.offset + src.stride*y + x]!
      (gray,gray,gray,65535))

/-- Every step writes all four destination channels and reads the selected source
pixel at that step. Coordinates refer to the full strided rectangles. -/
theorem drawRGBAMaskOver_strided (pixels : Pixels) (dst src mask : Region) (w h : Nat)
    (same : Bool) (hw : 0 < w) (hh : 0 < h) :
    drawRGBAMaskOver pixels dst src mask w h same =
      (stridedCoordinates w h (reverseRegion dst src w h same)).foldl (fun state (x,y) =>
        let offset := src.offset + src.stride*y + 4*x
        expectedMaskedPixel state (dst.offset + dst.stride*y + 4*x)
          (mask.offset + mask.stride*y + x)
          (state[offset]! * 257) (state[offset+1]! * 257)
          (state[offset+2]! * 257) (state[offset+3]! * 257)) pixels := by
  rw [drawRGBAMaskOver, backward_eq_reverseRegion _ _ _ _ _ hw hh]
  simpa only [Bool.false_and, Bool.false_eq_true, ↓reduceIte] using!
    overWith_coordinates pixels dst mask w h _ false
    (fun p x y => let a := src.offset + src.stride*y + 4*x
                  (p[a]! * 257, p[a+1]! * 257, p[a+2]! * 257, p[a+3]! * 257))

/-- The RGBA64At result supplies all four full-width channels, in the same
coordinate order as the direct RGBA source. -/
theorem drawRGBA64ImageMaskOver_strided (pixels : Pixels) (dst src mask : Region) (w h : Nat)
    (same : Bool) (hw : 0 < w) (hh : 0 < h)
    (sample : Pixels → Nat → Nat → Nat × Nat × Nat × Nat) :
    drawRGBA64ImageMaskOver pixels dst src mask w h same
      (fun p x y =>
        let (r,g,b,a) := sample p x y
        ([r,g,b,a],a)) =
      (stridedCoordinates w h (reverseRegion dst src w h same)).foldl (fun state (x,y) =>
        let (r,g,b,a) := sample state x y
        expectedMaskedPixel state (dst.offset + dst.stride*y + 4*x)
          (mask.offset + mask.stride*y + x) r g b a) pixels := by
  rw [drawRGBA64ImageMaskOver, backward_eq_reverseRegion _ _ _ _ _ hw hh]
  simpa only [Bool.false_and, Bool.false_eq_true, ↓reduceIte] using
    overWith_coordinates pixels dst mask w h _ false sample

private theorem foldl_keep (rows : List Nat) (pixels : Pixels) :
    rows.foldl (fun row _ => row) pixels = pixels := by
  induction rows <;> simp_all

theorem drawGrayMaskOver_empty (pixels : Pixels) (dst src mask : Region) (w h : Nat)
    (empty : w = 0 ∨ h = 0) :
    drawGrayMaskOver pixels dst src mask w h = pixels := by
  rcases empty with hw | hh <;> subst_vars <;>
    simp [drawGrayMaskOver, overWith, indices, foldl_keep]

theorem drawRGBAMaskOver_empty (pixels : Pixels) (dst src mask : Region) (w h : Nat)
    (same : Bool) (empty : w = 0 ∨ h = 0) :
    drawRGBAMaskOver pixels dst src mask w h same = pixels := by
  rcases empty with hw | hh <;> subst_vars <;>
    simp [drawRGBAMaskOver, overWith, indices, foldl_keep]

theorem drawRGBA64ImageMaskOver_empty (pixels : Pixels) (dst src mask : Region) (w h : Nat)
    (same : Bool) (sample : Pixels → Nat → Nat → List Nat × Nat)
    (empty : w = 0 ∨ h = 0) :
    drawRGBA64ImageMaskOver pixels dst src mask w h same sample = pixels := by
  rcases empty with hw | hh <;> subst_vars <;>
    simp [drawRGBA64ImageMaskOver, overWith, indices, foldl_keep]

private def dstFixture : Region := ⟨0,4,0,0⟩
private def srcFixture : Region := ⟨4,4,0,0⟩
private def maskFixture : Region := ⟨8,1,0,0⟩
private def fixture : Pixels := #[1,2,3,4,0,64,128,255,255]

theorem drawGlyphOver_zeroMask :
    drawGlyphOver #[1,2,3,4,0] dstFixture srcFixture 1 1 65535 1 2 65535 =
      #[1,2,3,4,0] := rfl
theorem drawGrayMaskOver_opaque :
    drawGrayMaskOver fixture dstFixture srcFixture maskFixture 1 1 =
      #[0,0,0,255,0,64,128,255,255] := rfl
theorem drawRGBAMaskOver_opaque :
    drawRGBAMaskOver fixture dstFixture srcFixture maskFixture 1 1 false =
      #[0,64,128,255,0,64,128,255,255] := rfl
theorem drawRGBA64ImageMaskOver_opaque :
    drawRGBA64ImageMaskOver fixture dstFixture srcFixture maskFixture 1 1 false
      (fun _ _ _ => ([0,257,32768,65535],65535)) =
      #[0,1,128,255,0,64,128,255,255] := rfl

end GoLean.Image.Draw
