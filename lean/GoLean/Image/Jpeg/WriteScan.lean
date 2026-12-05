import GoLean.Image.Jpeg.WriteBlock

namespace GoLean.Image.Jpeg

/-- Gray, or color with a projection that supplies normalized coordinates. -/
inductive ScanSource where
  | gray (pixels : Array Nat)
  | color (sample : BlockGeometry → List RGB)

private def tiles (width height step : Nat) : List BlockGeometry :=
  ((List.range ((height + step - 1) / step)).flatMap fun y =>
    (List.range ((width + step - 1) / step)).map fun x => ⟨width,height,x*step,y*step⟩)

private def pushBlock (quant : Array Nat) (table : Nat) (samples : List Nat)
    (s : MarkerWriter) (previous : Int) : MarkerWriter × Int :=
  let (out,dc,_) := writeBlock s (samples.map (BitVec.ofNat 32)).toArray quant table previous
  (out,dc)

private structure ScanState where
  writer : MarkerWriter
  y : Int := 0
  cb : Int := 0
  cr : Int := 0

/-- Go 1.27.0 image/jpeg/writer.go:509–562. Source projections use the
same edge replication as the block samplers, with positive quantizers. -/
def writeSOS (s : MarkerWriter) (source : ScanSource) (width height : Nat)
    (luma chroma : Array Nat) : MarkerWriter :=
  let result := match source with
    | .gray pixels =>
      let initial := encoderWrite s [255,218,0,8,1,1,0,0,63,0]
      ((tiles width height 8).foldl (fun (out,previous) g =>
        pushBlock luma 0 (grayToY g pixels) out previous) (initial,0)).1
    | .color sample =>
      let initial : ScanState := ⟨encoderWrite s [255,218,0,12,3,1,0,2,17,3,17,0,63,0],0,0,0⟩
      ((tiles width height 16).foldl (fun scan g =>
        let quads := (List.range 4).map fun i =>
          sample { g with startX := g.startX + 8*(i%2), startY := g.startY + 8*(i/2) }
        let (out,y) := quads.foldl (fun (out,previous) pixels =>
          pushBlock luma 0 (pixels.map Prod.fst) out previous) (scan.writer,scan.y)
        let cbBlocks := (quads.map fun pixels => (pixels.map fun (_,cb,_) => cb).toArray).toArray
        let crBlocks := (quads.map fun pixels => (pixels.map fun (_,_,cr) => cr).toArray).toArray
        let (out,cb) := pushBlock chroma 1 (scale cbBlocks) out scan.cb
        let (out,cr) := pushBlock chroma 1 (scale crBlocks) out scan.cr
        ⟨out,y,cb,cr⟩) initial).writer
  emit result 127 7

theorem writeSOS_emptyGray :
    (writeSOS {} (.gray #[]) 0 0 #[] #[]).bytes = [255,218,0,8,1,1,0,0,63,0] := rfl

end GoLean.Image.Jpeg
