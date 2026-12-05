import GoLean.Image.Jpeg.DecodeConfig
import GoLean.Image.Jpeg.ScanDecode
import GoLean.Image.Jpeg.QuantTables
import GoLean.Image.Jpeg.ProgressiveImage
import GoLean.Image.Jpeg.RGBConversion
import GoLean.Image.Jpeg.ApplyBlack

namespace GoLean.Image.Jpeg

structure DecodedImage where
  model : Nat
  width : Nat
  height : Nat
  planes : List (List Nat)
  ratio : Nat

private structure DecoderState where
  scan : ScanDecodeState
  jfif : Bool := false
  adobeValid : Bool := false
  adobe : Nat := 0

private def byteErrorCode : ByteError → Nat
  | .shortInput => 33
  | .missingStuffing => 34
  | .unreadBuffer => 3

private def huffmanErrorCode : HuffmanError → Nat
  | .input e => byteErrorCode e
  | .uninitialized => 36
  | .badCode => 37

private def entropyErrorCode : ScanEntropyError → Nat
  | .huffman e => huffmanErrorCode e
  | .input e => byteErrorCode e
  | .excessiveDC => 38
  | .refine (.input e) => byteErrorCode e
  | .refine (.huffman e) => huffmanErrorCode e
  | .refine .unexpectedCode => 39
  | .refine .excessCoefficients => 40
  | .refine .invalidDC => 41

private def scanErrorCode : ScanError → Nat
  | .header 1 => 15
  | .header 3 => 3
  | .header e => 20+e
  | .entropy e => entropyErrorCode e
  | .restart .badMarker => 42
  | .restart (.input _) => 3

private def replaceBuffer (s : DecoderState) (bits : HuffmanBits) (scratch : Array Nat) : DecoderState :=
  { s with scan := { s.scan with frame := { s.scan.frame with bits,scratch } } }

private def skipSegment (s : DecoderState) (n : Nat) : Except Nat DecoderState :=
  let (err,bits) := ignore s.scan.frame.bits n
  if err.isSome then .error 3 else .ok (replaceBuffer s bits s.scan.frame.scratch)

private def dispatchSegment (s : DecoderState) (marker n : Nat) : Except Nat DecoderState := do
  let frame := s.scan.frame
  if marker == 192 || marker == 193 || marker == 194 then
    let (err,frame) := processSOF frame n
    if err != 0 then throw err
    return { s with scan := { s.scan with frame, baseline := marker == 192, progressive := marker == 194 } }
  else if marker == 196 then
    let (err,next) := processDHT ⟨frame.bits,frame.scratch,s.scan.huffman,s.scan.baseline⟩ n
    if err != 0 then throw (if err == 1 then 3 else 43+err)
    let s := replaceBuffer s next.bits next.scratch
    return { s with scan := { s.scan with huffman := next.tables } }
  else if marker == 219 then
    let tables := s.scan.quant.map (fun q => q.map BitVec.toNat)
    let (err,next) := processDQT ⟨frame.bits,frame.scratch,tables⟩ n
    match err with
    | some .shortInput => throw 3
    | some .badIndex => throw 7
    | some .badPrecision => throw 50
    | some .badLength => throw 51
    | none =>
      let s := replaceBuffer s next.bits next.scratch
      return { s with scan := { s.scan with quant := next.tables.map (fun q => q.map (BitVec.ofNat 32)) } }
  else if marker == 218 then
    let (err,scan) := processSOS s.scan n
    if let some e := err then throw (scanErrorCode e)
    return { s with scan }
  else if marker == 221 || marker == 224 || marker == 238 then
    let ms : DecoderMarkers := ⟨frame.bits,frame.scratch,s.scan.interval,s.jfif,s.adobeValid,s.adobe⟩
    if marker == 221 then
      let (badLength,err,next) := processDRI ms n
      if badLength then throw 52
      if err.isSome then throw 3
      let s := replaceBuffer s next.bits next.scratch
      return { s with scan := { s.scan with interval := next.restartInterval } }
    else
      let (err,next) := if marker == 224 then processApp0Marker ms n else processApp14Marker ms n
      if err.isSome then throw 3
      let s := replaceBuffer s next.bits next.scratch
      return { s with jfif := next.jfif, adobeValid := next.adobeValid, adobe := next.adobeTransform }
  else if marker == 254 || (marker ≥ 224 && marker ≤ 239) then skipSegment s n
  else throw (if marker < 192 then 12 else 13)

private def decodeSegments (s : DecoderState) : Nat → Except Nat DecoderState
  | 0 => .error 3
  | fuel+1 => do
    let (pair,bits) := readPair s.scan.frame.bits
    let some (a,b) := pair | throw 3
    let (marker,bits) := markerWindow bits a b (remaining bits+1)
    let marker ← marker
    let s := replaceBuffer s bits s.scan.frame.scratch
    match marker with
    | none => decodeSegments s fuel
    | some 217 => return s
    | some marker =>
      if marker ≥ 208 && marker ≤ 215 then decodeSegments s fuel
      else
        let (size,bits) := readPair bits
        let some (a,b) := size | throw 3
        let length := 256*a+b
        if length < 2 then throw 11
        let s ← dispatchSegment (replaceBuffer s bits s.scan.frame.scratch) marker (length-2)
        decodeSegments s fuel

private def assemble (s : ScanDecodeState) (l : ImageLayout) : Array (Array Nat) :=
  let sizes := #[l.yLength,l.cLength,l.cLength,l.blackLength]
  let strides := #[l.yStride,l.cStride,l.cStride,l.blackStride]
  let patches := if !s.progressive then s.patches.reverse
    else
      let f := s.frame
      let components := (List.range f.count).map fun i =>
        let c := f.components[i]!
        ProgressiveComponent.mk c.h c.v strides[i]!
          (if l.flex then c.expandH else 1) (if l.flex then c.expandV else 1)
          s.quant[c.quant]! s.saved[i]!
      (reconstructProgressiveImage f.width f.height f.maxH f.maxV components).map (fun p =>
        ⟨p.component,p.patch⟩)
  patches.foldl (fun (planes : Array (Array Nat)) entry =>
    let p := entry.patch
    let i := entry.component
    let dst := p.pixels.zipIdx.foldl (fun (out : Array Nat) (v,j) =>
      out.set! (p.origin + j/p.width*strides[i]! + j%p.width) v) planes[i]!
    planes.set! i dst) (sizes.map fun n => Array.replicate n 0)

private def finishDecode (s : DecoderState) : Except Nat DecodedImage := do
  let some l := s.scan.layout | throw 14
  let p := assemble s.scan l
  let f := s.scan.frame
  let hDiv := if l.ratio == 4 || l.ratio == 5 then 4 else if l.ratio == 1 || l.ratio == 2 then 2 else 1
  let vDiv := if l.ratio == 2 || l.ratio == 3 || l.ratio == 5 then 2 else 1
  let color := fun (i : Nat) => (f.components[i]! : FrameComponent)
  if f.count == 1 then
    return ⟨1,l.width,l.height,[p[0]!.toList],0⟩
  else if f.count == 4 then
    let plane := fun i stride => ColorPlane.mk p[i]! stride ((color i).h != (color 0).h || (color i).v != (color 0).v)
    let result := applyBlack ⟨s.adobeValid,s.adobe,l.width,l.height,0,0,hDiv,vDiv,
                              plane 0 l.yStride,plane 1 l.cStride,plane 2 l.cStride,plane 3 l.blackStride⟩
    let some pixels := result | throw 53
    return ⟨4,l.width,l.height,[pixels],0⟩
  else if isRGB s.jfif s.adobeValid s.adobe.toUInt8 (color 0).id.toUInt8
      (color 1).id.toUInt8 (color 2).id.toUInt8 then
    let factors : Sampling := ⟨(color 0).h,(color 1).h,(color 2).h,(color 0).v,(color 1).v,(color 2).v⟩
    let some pixels := convertToRGB factors ⟨l.width,l.height,0,vDiv,l.yStride,l.cStride,p[0]!,p[1]!,p[2]!⟩
      | throw 9
    return ⟨3,l.width,l.height,[pixels],0⟩
  else return ⟨2,l.width,l.height,[p[0]!.toList,p[1]!.toList,p[2]!.toList],l.ratio⟩

/-- Go 1.27.0 image/jpeg/reader.go:525–670. Finite input, fresh decoder. -/
def decoderDecode (bytes : List Nat) (configOnly : Bool) : Except Nat (Option DecodedImage) := do
  if configOnly then
    decodeConfigOnly bytes
    return none
  let (first,bits) := readPair ⟨⟨#[],0,0,bytes⟩,0,0,0⟩
  let some (a,b) := first | throw 3
  if a != 255 || b != 216 then throw 10
  let f : FrameHeader := ⟨bits,Array.replicate 128 0,0,0,0,0,0,Array.replicate 4 {}⟩
  let scan : ScanDecodeState :=
    ⟨f,false,false,0,0,Array.replicate 8 { size := 0 },
      Array.replicate 4 (Array.replicate 64 0),none,Array.replicate 4 none,[]⟩
  let result ← decodeSegments ⟨scan,false,false,0⟩ (bytes.length+1)
  return some (← finishDecode result)

/-- Go 1.27.0 image/jpeg/reader.go:796–799. -/
def decode (bytes : List Nat) : Except Nat (Option DecodedImage) := decoderDecode bytes false

theorem decoderDecode_empty : decoderDecode [] false = .error 3 := rfl
theorem decode_empty : decode [] = .error 3 := rfl

end GoLean.Image.Jpeg
