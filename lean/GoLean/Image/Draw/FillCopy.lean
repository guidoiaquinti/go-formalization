namespace GoLean.Image.Draw

abbrev Pixels := Array Nat

structure Region where
  offset : Nat
  stride : Nat
  x : Nat
  y : Nat

def atPixel (r : Region) (bytes x y : Nat) : Nat :=
  r.offset + r.stride*y + bytes*x

private def ordered (size : Nat) (backward : Bool) : List Nat :=
  let ids := List.range size
  if backward then ids.reverse else ids

def put (pixels : Pixels) (atIndex : Nat) (channels : List Nat) : Pixels :=
  (channels.zipIdx).foldl (fun p (value, i) => p.set! (atIndex+i) value) pixels

private def over (dst src alpha : Nat) : Nat :=
  ((dst * ((65535-alpha)*257) / 65535 + src) / 256) % 256

def blend (pixels : Pixels) (offset : Nat) (source : List Nat) (alpha : Nat) : Pixels :=
  let values := source.zipIdx |>.map fun (s,i) => over pixels[offset+i]! s alpha
  put pixels offset values

/-- Go 1.27.0 image/draw/draw.go:389–409. Channels are premultiplied 16-bit values. -/
def drawFillOver (pixels : Pixels) (dst : Region) (w h : Nat)
    (red green blue alpha : Nat) : Pixels :=
  (List.range h).foldl (fun state y =>
    (List.range w).foldl (fun cur x =>
      blend cur (atPixel dst 4 x y) [red,green,blue,alpha] alpha) state) pixels

private def copyRow (pixels : Pixels) (dest source length : Nat) : Pixels :=
  put pixels dest ((pixels.extract source (source+length)).toList)

/-- Go 1.27.0 image/draw/draw.go:411–433. Fill the first row and then copy it. -/
def drawFillSrc (pixels : Pixels) (dst : Region) (w h : Nat)
    (red green blue alpha : Nat) : Pixels :=
  let raw := [red,green,blue,alpha].map fun c => c / 256 % 256
  let first := (List.range w).foldl (fun state x => put state (atPixel dst 4 x 0) raw) pixels
  (List.range (h-1)).foldl (fun state y => copyRow state (atPixel dst 4 0 (y+1))
    dst.offset (4*w)) first

/-- Go 1.27.0 image/draw/draw.go:435–478. Reading source pixels at each step
preserves the effects of deliberately reversing the physical traversal. -/
def drawCopyOver (pixels : Pixels) (dst src : Region) (w h : Nat) : Pixels :=
  let backward := dst.y > src.y || (dst.y == src.y && dst.x > src.x)
  (ordered h backward).foldl (fun state y =>
    (ordered w backward).foldl (fun cur x =>
      let offset := atPixel src 4 x y
      let source := (List.range 4).map fun i => cur[offset+i]! * 257
      blend cur (atPixel dst 4 x y) source (cur[offset+3]! * 257)) state) pixels

/-- Go 1.27.0 image/draw/draw.go:483–505. Slice copy snapshots a row. -/
def drawCopySrc (pixels : Pixels) (dst src : Region) (bytesPerRow h : Nat) : Pixels :=
  (ordered h (dst.y > src.y)).foldl (fun state y =>
    copyRow state (atPixel dst 1 0 y) (atPixel src 1 0 y) bytesPerRow) pixels

/-- The window changes exactly those byte indices with a replacement value.
In particular, row padding and bytes before and after the window are preserved. -/
def replaceWindow (pixels : Pixels) (start : Nat) (bytes : List Nat) : Pixels :=
  pixels.mapIdx fun i previous =>
    if i < start then previous else bytes[i - start]?.getD previous

private theorem put_byte (pixels : Pixels) (start : Nat) (bytes : List Nat) (i : Nat) :
    (put pixels start bytes)[i]? =
      if i < start then pixels[i]? else
        pixels[i]?.map fun previous => bytes[i - start]?.getD previous := by
  induction bytes generalizing pixels start with
  | nil => by_cases h : i < start <;> simp [put, h]
  | cons v rest ih =>
    have step : put pixels start (v :: rest) = put (pixels.set! start v) (start + 1) rest := by
      unfold put
      rw [List.zipIdx_cons', List.foldl_cons, List.zipIdx_eq_map_add]
      simp only [List.foldl_map, Prod.map_fst, Prod.map_snd, id_eq, Nat.add_zero, Nat.zero_add, Nat.add_assoc, Nat.add_comm 1]
    rw [step, ih]
    by_cases h : i < start
    · have ne : start ≠ i := by omega
      simp [h, show i < start + 1 by omega, Array.set!, ne]
    by_cases same : i = start
    · subst i
      simp only [Nat.lt_succ_self, ite_true, Nat.lt_irrefl, ite_false, Nat.sub_self,
        List.getElem?_cons_zero, Option.getD_some]
      by_cases inBounds : start < pixels.size <;>
        simp [Array.set!, inBounds]
    · have after : ¬ i < start + 1 := by omega
      rw [ite_eq_right h, ite_eq_right after]
      simp [Array.set!, Ne.symm same,
        show i - start = (i - (start + 1)) + 1 by omega]

theorem put_eq_window (pixels : Pixels) (start : Nat) (bytes : List Nat) :
    put pixels start bytes = replaceWindow pixels start bytes := by
  apply Array.ext'
  apply List.ext_getElem?
  intro i
  simp only [Array.getElem?_toList, put_byte, replaceWindow, Array.getElem?_mapIdx]
  split <;> simp_all

private theorem snapshot_eq (pixels : Pixels) (source length : Nat) :
    (pixels.extract source (source + length)).toList =
      (List.range (min length (pixels.size - source))).map
        (fun i => pixels[source + i]!) := by
  apply List.ext_getElem
  · simp
  · intro i hi hj
    simp only [Array.length_toList, Array.size_extract] at hi
    simp only [Array.getElem_toList, Array.getElem_extract, List.getElem_map, List.getElem_range]
    exact (getElem!_pos pixels (source + i) (by omega)).symm

/-- Each row uses bytes read before its first write. The row extent excludes padding. -/
def snapshotRow (pixels : Pixels) (dest source length : Nat) : Pixels :=
  replaceWindow pixels dest ((List.range (min length (pixels.size - source))).map
    (fun i => pixels[source + i]!))

private theorem copyRow_eq_snapshot (pixels : Pixels) (dest source length : Nat) :
    copyRow pixels dest source length = snapshotRow pixels dest source length := by
  simp only [copyRow, snapshotRow, put_eq_window, snapshot_eq]

theorem drawCopySrc_rows (pixels : Pixels) (dst src : Region) (bytesPerRow h : Nat) :
    drawCopySrc pixels dst src bytesPerRow h =
      let rows := if src.y < dst.y then (List.range h).reverse else List.range h
      rows.foldl (fun buffer row =>
        snapshotRow buffer (dst.offset + dst.stride * row) (src.offset + src.stride * row)
          bytesPerRow) pixels := by
  simp only [drawCopySrc, ordered, atPixel, Nat.mul_zero, Nat.add_zero, copyRow_eq_snapshot, decide_eq_true_eq]

theorem drawFillSrc_rows (pixels : Pixels) (dst : Region) (w h red green blue alpha : Nat) :
    drawFillSrc pixels dst w h red green blue alpha =
      let color := [red / 256 % 256, green / 256 % 256, blue / 256 % 256, alpha / 256 % 256]
      let first := (List.range w).foldl
        (fun buffer x => replaceWindow buffer (dst.offset + 4 * x) color) pixels
      (List.range (h - 1)).foldl (fun buffer row =>
        snapshotRow buffer (dst.offset + dst.stride * (row + 1)) dst.offset (4 * w)) first := by
  simp only [drawFillSrc, List.map_cons, List.map_nil, atPixel, Nat.mul_zero, Nat.add_zero,
    put_eq_window, copyRow_eq_snapshot]

/-- Compute one output byte using a common denominator for both terms. -/
private def expectedOverChannel (dst src alpha : Nat) : Nat :=
  ((257 * dst * (65535 - alpha) + src * 65535) / (65535 * 256)) % 256

private theorem over_eq_expected (dst src alpha : Nat) :
    over dst src alpha = expectedOverChannel dst src alpha := by
  unfold over expectedOverChannel
  rw [← Nat.div_div_eq_div_mul, Nat.mul_comm src 65535,
    Nat.add_mul_div_left _ _ (by decide : 0 < 65535)]
  have scale : 257 * dst * (65535 - alpha) = dst * ((65535 - alpha) * 257) := by
    ac_rfl
  rw [scale]

private def expectedOverPixel (pixels : Pixels) (offset r g b a : Nat) : Pixels :=
  replaceWindow pixels offset
    [expectedOverChannel pixels[offset]! r a,
     expectedOverChannel pixels[offset + 1]! g a,
     expectedOverChannel pixels[offset + 2]! b a,
     expectedOverChannel pixels[offset + 3]! a a]

private theorem blend_four (pixels : Pixels) (offset r g b a : Nat) :
    blend pixels offset [r, g, b, a] a = expectedOverPixel pixels offset r g b a := by
  simp only [blend, expectedOverPixel, put_eq_window, List.zipIdx_cons', List.zipIdx_nil,
    List.map_cons, List.map_nil, Nat.add_zero, Prod.map_fst, Prod.map_snd, id_eq, over_eq_expected]

private def overCoordinates (w h : Nat) (reverse : Bool) : List (Nat × Nat) :=
  let rows := if reverse then (List.range h).reverse else List.range h
  let columns := if reverse then (List.range w).reverse else List.range w
  rows.flatMap (fun y => columns.map (fun x => (x, y)))

/-- Every covered location receives the same source color. Replacement
windows leave the remaining bytes, including row padding, intact. -/
theorem drawFillOver_region (pixels : Pixels) (dst : Region) (w h r g b a : Nat) :
    drawFillOver pixels dst w h r g b a =
      (overCoordinates w h false).foldl (fun buffer (x, y) =>
        expectedOverPixel buffer (dst.offset + dst.stride * y + 4 * x) r g b a) pixels := by
  simp only [drawFillOver, overCoordinates, Bool.false_eq_true, ite_false, List.foldl_flatMap,
    List.foldl_map, atPixel, blend_four]

private def copyOverReverse (dst src : Region) : Bool :=
  if dst.y < src.y ∨ (dst.y = src.y ∧ dst.x ≤ src.x) then false else true

private theorem copyOverReverse_eq (dst src : Region) :
    (decide (dst.y > src.y) || (dst.y == src.y && decide (dst.x > src.x))) =
      copyOverReverse dst src := by
  rw [Bool.eq_iff_iff]
  simp [copyOverReverse]
  omega

/-- Process the complete strided region. The four source bytes come from the
buffer before each corresponding destination write, with both axes
reversed when the destination follows the source. -/
theorem drawCopyOver_region (pixels : Pixels) (dst src : Region) (w h : Nat) :
    drawCopyOver pixels dst src w h =
      (overCoordinates w h (copyOverReverse dst src)).foldl (fun buffer (x, y) =>
        let source := src.offset + src.stride * y + 4 * x
        expectedOverPixel buffer (dst.offset + dst.stride * y + 4 * x)
          (257 * buffer[source]!) (257 * buffer[source + 1]!)
          (257 * buffer[source + 2]!) (257 * buffer[source + 3]!)) pixels := by
  simp [drawCopyOver, copyOverReverse_eq, overCoordinates, ordered, List.foldl_flatMap,
    List.foldl_map, atPixel, List.range_succ, Nat.mul_comm, blend_four]

theorem drawFillOver_zeroRows (pixels : Pixels) (dst : Region) (w r g b a : Nat) :
    drawFillOver pixels dst w 0 r g b a = pixels := rfl
theorem drawFillSrc_pixel :
    drawFillSrc #[0,0,0,0] ⟨0,4,0,0⟩ 1 1 255 256 32768 65535 =
      #[0,1,128,255] := rfl
theorem drawCopyOver_zeroRows (pixels : Pixels) (dst src : Region) (w : Nat) :
    drawCopyOver pixels dst src w 0 = pixels := by
  simp [drawCopyOver, ordered]
theorem drawCopySrc_zeroRows (pixels : Pixels) (dst src : Region) (bytes : Nat) :
    drawCopySrc pixels dst src bytes 0 = pixels := by
  simp [drawCopySrc, ordered]

end GoLean.Image.Draw
