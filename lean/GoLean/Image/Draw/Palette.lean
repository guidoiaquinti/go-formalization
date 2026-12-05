import GoLean.Image.Draw.Composite
import GoLean.Image.Color.PaletteIndex

namespace GoLean.Image.Draw

structure PaletteFrame where
  src : CompositeBuffer
  dst : Array Nat
  palette : Array Color16
  stride : Nat
  intWidth : Nat
  dstBounds : Rectangle
  srcBounds : Rectangle

private abbrev ErrorVector := Int × Int × Int × Int

private def transfer (dst : ErrorVector) (e : ErrorVector) (weight : Int) : ErrorVector :=
  let (r,g,b,a) := dst
  let (er,eg,eb,ea) := e
  (r+weight*er,g+weight*eg,b+weight*eb,a+weight*ea)

private def corrected (s : Color16) (e : ErrorVector) : Color16 :=
  let (r,g,b,a) := s
  let (er,eg,eb,ea) := e
  let component (c : Nat) (d : Int) := (clamp ((c : Int) + d.tdiv 16)).toNat
  (component r er,component g eg,component b eb,component a ea)

private def residual (query chosen : Color16) : ErrorVector :=
  let (r,g,b,a) := query
  let (qr,qg,qb,qa) := chosen
  ((r : Int)-qr,(g : Int)-qg,(b : Int)-qb,(a : Int)-qa)

private def toPaletteRGBA (channels : Color16) : GoLean.Image.Color.PaletteRGBA :=
  let (r,g,b,a) := channels
  (BitVec.ofNat 32 r,BitVec.ofNat 32 g,BitVec.ofNat 32 b,BitVec.ofNat 32 a)

private def position (frame : PaletteFrame) (bounds : Rectangle) (origin : Point) (x y : Nat) : Nat :=
  (origin.y+(y : Int)-bounds.lower.y).toNat * frame.stride +
    (origin.x+(x : Int)-bounds.lower.x).toNat

/-- Go 1.27.0 image/draw/draw.go:956–1089. Destination quantizes through
the given nonempty palette, either directly or via Set and At. -/
def drawPaletted (frame : PaletteFrame) (r : Rectangle) (sp : Point) (dither : Bool) : Array Nat :=
  let width := (r.upper.x-r.lower.x).toNat
  let height := (r.upper.y-r.lower.y).toNat
  let zeros := Array.replicate (width+2) ((0,0,0,0) : ErrorVector)
  let palette := frame.palette.toList.map fun c => some (.ok (toPaletteRGBA c))
  let (result, _) := (List.range height).foldl (fun (output, errors) y =>
    let (output, _, following) := (List.range width).foldl (fun (output, current, following) x =>
      let src := frame.src[position frame frame.srcBounds sp x y]!
      let query := if dither then corrected src current[x+1]! else src
      let (_, chosen) := GoLean.Image.Color.paletteIndex (some (.ok (toPaletteRGBA query))) palette
      let choice := chosen.toOption.getD 0
      let output := output.set! (position frame frame.dstBounds r.lower x y) choice
      if dither then
        let e := residual query frame.palette[choice]!
        let next := following.set! x (transfer following[x]! e 3)
        let next := next.set! (x+1) (transfer next[x+1]! e 5)
        let next := next.set! (x+2) (transfer next[x+2]! e 1)
        let row := current.set! (x+2) (transfer current[x+2]! e 7)
        (output, row, next)
      else (output, current, following)) (output, errors, zeros)
    (output, following)) (frame.dst, zeros)
  result

/-- Go 1.27.0 image/draw/draw.go:72–79. -/
def floydSteinbergDraw (frame : PaletteFrame) (r : Rectangle) (sp : Point) : Array Nat :=
  let (clipped,origin,_) := clip frame.intWidth r frame.dstBounds frame.srcBounds sp none none
  if rectangleEmpty clipped then frame.dst else drawPaletted frame clipped origin true

private def paletteRGBAOf (c : Color16) : GoLean.Image.Color.PaletteRGBA :=
  (BitVec.ofNat 32 c.1, BitVec.ofNat 32 c.2.1, BitVec.ofNat 32 c.2.2.1, BitVec.ofNat 32 c.2.2.2)

private def clampedPaletteQuery (s : Color16) (e : ErrorVector) : Color16 :=
  let channel (source : Nat) (incoming : Int) :=
    (min 65535 (max 0 (source + incoming.tdiv 16))).toNat
  (channel s.1 e.1, channel s.2.1 e.2.1, channel s.2.2.1 e.2.2.1, channel s.2.2.2 e.2.2.2)

private def quantizationError (q selected : Color16) : ErrorVector :=
  ((q.1 : Int) - selected.1, (q.2.1 : Int) - selected.2.1,
    (q.2.2.1 : Int) - selected.2.2.1, (q.2.2.2 : Int) - selected.2.2.2)

private def addWeighted (existing error : ErrorVector) (weight : Int) : ErrorVector :=
  (existing.1 + error.1 * weight, existing.2.1 + error.2.1 * weight,
    existing.2.2.1 + error.2.2.1 * weight, existing.2.2.2 + error.2.2.2 * weight)

private def addDiffusionError (errors : Array ErrorVector) (i : Nat) (error : ErrorVector)
    (weight : Int) : Array ErrorVector :=
  errors.set! i (addWeighted errors[i]! error weight)

private theorem rgba_eq (s : Color16) : toPaletteRGBA s = paletteRGBAOf s := by
  rcases s with ⟨r, g, b, a⟩
  rfl

private theorem correction_eq (s : Color16) (e : ErrorVector) :
    corrected s e = clampedPaletteQuery s e := by
  rcases s with ⟨r, g, b, a⟩
  rcases e with ⟨er, eg, eb, ea⟩
  unfold corrected clampedPaletteQuery clamp
  repeat' apply Prod.ext
  all_goals dsimp
  all_goals omega

private theorem residual_eq (q selected : Color16) :
    residual q selected = quantizationError q selected := by
  rcases q with ⟨r, g, b, a⟩
  rcases selected with ⟨sr, sg, sb, sa⟩
  rfl

private theorem transfer_eq (existing error : ErrorVector) (weight : Int) :
    transfer existing error weight = addWeighted existing error weight := by
  rcases existing with ⟨r, g, b, a⟩
  rcases error with ⟨er, eg, eb, ea⟩
  simp [transfer, addWeighted, Int.mul_comm]

/-- Row-major quantization. Incoming signed error is divided toward zero
before clamping the query. A strict-minimum palette selection keeps the first
entry at equal distance. Error is sent east (7) and to the next row at
southwest (3), south (5) and southeast (1). -/
def paletteRaster (frame : PaletteFrame) (r : Rectangle) (sp : Point) (dither : Bool) : Array Nat :=
  let width := (r.upper.x - r.lower.x).toNat
  let height := (r.upper.y - r.lower.y).toNat
  let blank := Array.replicate (width + 2) ((0, 0, 0, 0) : ErrorVector)
  let entries := frame.palette.toList.map fun c => some (.ok (paletteRGBAOf c))
  let address (bounds : Rectangle) (origin : Point) (x y : Nat) :=
    (origin.y + (y : Int) - bounds.lower.y).toNat * frame.stride +
      (origin.x + (x : Int) - bounds.lower.x).toNat
  let final := (List.range height).foldl (fun (canvas, incoming) y =>
    let finished := (List.range width).foldl (fun (canvas, current, next) x =>
      let sample := frame.src[address frame.srcBounds sp x y]!
      let query := if dither then clampedPaletteQuery sample current[x + 1]! else sample
      let nearest := (GoLean.Image.Color.paletteIndex (some (.ok (paletteRGBAOf query))) entries).2
      let i := nearest.toOption.getD 0
      let updated := canvas.set! (address frame.dstBounds r.lower x y) i
      if dither then
        let error := quantizationError query frame.palette[i]!
        let east := addDiffusionError current (x + 2) error 7
        let southwest := addDiffusionError next x error 3
        let south := addDiffusionError southwest (x + 1) error 5
        let southeast := addDiffusionError south (x + 2) error 1
        (updated, east, southeast)
      else (updated, current, next)) (canvas, incoming, blank)
    (finished.1, finished.2.2)) (frame.dst, blank)
  final.1

theorem drawPaletted_raster (frame : PaletteFrame) (r : Rectangle)
    (sp : Point) (dither : Bool) :
    drawPaletted frame r sp dither = paletteRaster frame r sp dither := by
  simp only [drawPaletted, paletteRaster, position, correction_eq, rgba_eq, residual_eq,
    transfer_eq, addDiffusionError]

theorem floydSteinbergDraw_raster (frame : PaletteFrame) (r : Rectangle) (sp : Point) :
    floydSteinbergDraw frame r sp =
      let clipped := clip frame.intWidth r frame.dstBounds frame.srcBounds sp none none
      if rectangleEmpty clipped.1 then frame.dst else
        paletteRaster frame clipped.1 clipped.2.1 true := by
  simp only [floydSteinbergDraw, drawPaletted_raster]

private def one : Rectangle := ⟨pt 0 0,pt 1 1⟩
private def exampleFrame : PaletteFrame :=
  ⟨#[(65535,65535,65535,65535)], #[0], #[(0,0,0,65535),(65535,65535,65535,65535)],
    1,64,one,one⟩

theorem drawPaletted_white :
    drawPaletted exampleFrame one (pt 0 0) false = #[1] := by decide
theorem floydSteinbergDraw_white :
    floydSteinbergDraw exampleFrame one (pt 0 0) = #[1] := by decide

end GoLean.Image.Draw
