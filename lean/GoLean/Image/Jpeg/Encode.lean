import GoLean.Image.Jpeg.WriteScan

namespace GoLean.Image.Jpeg

private def lumaQuant : List Nat := [
  16,11,12,14,12,10,16,14,13,14,18,17,16,19,24,40,
  26,24,22,22,24,49,35,37,29,40,58,51,61,60,57,51,
  56,55,64,72,92,78,64,68,87,69,55,56,80,109,81,87,
  95,98,103,104,103,62,77,113,121,112,100,120,92,101,103,99]

private def chromaQuant : List Nat :=
  [17,18,18,24,21,24,47,26,26,47,99,66,56,66,99,99] ++ List.replicate 48 99

private def qualityScale (option : Option Int) : Nat :=
  let q := (min 100 (max 1 (option.getD 75))).toNat
  if q < 50 then 5000 / q else 200 - 2*q

/-- Go 1.27.0 image/jpeg/writer.go:575–641. The writer model records
the direct writer interface. A successful buffered writer emits the same bytes. -/
def encode (s : MarkerWriter) (source : ScanSource) (width height : Nat)
    (quality : Option Int) : Option MarkerWriter :=
  if width ≥ 65536 || height ≥ 65536 then none else
    let scale := qualityScale quality
    let quant := fun base => base.map (fun x => min 255 (max 1 ((x*scale+50)/100)))
    let luma := quant lumaQuant
    let chroma := quant chromaQuant
    let components := match source with
      | .gray _ => 1
      | .color _ => 3
    let s := encoderWrite s [255,216]
    let s := writeDQT s luma chroma
    let s := writeSOF0 s width height components
    let s := writeDHT s components
    let s := writeSOS s source width height luma.toArray chroma.toArray
    some (encoderFlush (encoderWrite s [255,217]))

theorem encode_largeWidth (s : MarkerWriter) (source : ScanSource) (w h : Nat)
    (q : Option Int) (large : 65536 ≤ w) :
    encode s source w h q = none := by simp [encode, large]

end GoLean.Image.Jpeg
