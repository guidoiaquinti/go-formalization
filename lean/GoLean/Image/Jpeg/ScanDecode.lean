import GoLean.Image.Jpeg.FrameHeader
import GoLean.Image.Jpeg.MakeImage
import GoLean.Image.Jpeg.Refine
import GoLean.Image.Jpeg.RestartMarker
import GoLean.Image.Jpeg.ReconstructBlock

namespace GoLean.Image.Jpeg

structure ScanSelector where
  component : Nat
  dcTable : Nat
  acTable : Nat
  deriving Inhabited

structure ScanHeader where
  selectors : Array ScanSelector
  first : Nat
  last : Nat
  high : Nat
  low : Nat

private def scanSelectors (frame : FrameHeader) (baseline : Bool) (header : Array Nat)
    (count : Nat) : Except Nat (Array ScanSelector × Nat) :=
  (List.range count).foldlM (fun (selectors,total) i => do
    let id := header[1+2*i]!
    let indices := (List.range frame.count).filter (fun j => frame.components[j]!.id == id)
    let some index := indices.getLast? | throw 5
    if selectors.any (fun s => s.component == index) then throw 6
    let sample := frame.components[index]!
    let dc := header[2+2*i]! / 16
    let ac := header[2+2*i]! % 16
    if dc > 3 || (baseline && dc > 1) then throw 7
    if ac > 3 || (baseline && ac > 1) then throw 8
    return (selectors.push ⟨index,dc,ac⟩,total+sample.h*sample.v)) (#[],0)

/-- Header validation for Go 1.27.0 image/jpeg/scan.go:60–153.
The returned state includes the partial header on input errors. -/
def readScanHeader (frame : FrameHeader) (baseline progressive : Bool) (length : Nat) :
    Except Nat ScanHeader × FrameHeader :=
  if frame.count == 0 then (.error 1,frame)
  else if length < 6 || length > 4+2*frame.count || length%2 != 0 then (.error 2,frame)
  else
    let (err,header,bits) := readFull frame.bits (frame.scratch.extract 0 length)
    let next := { frame with bits, scratch := header ++ frame.scratch.extract length frame.scratch.size }
    let result : Except Nat ScanHeader := do
      if err.isSome then throw 3
      let count := header[0]!
      if length != 4+2*count then throw 4
      let (selectors,total) ← scanSelectors frame baseline header count
      if frame.count > 1 && total > 10 then throw 9
      if !progressive then return ⟨selectors,0,63,0,0⟩
      let first := header[1+2*count]!
      let last := header[2+2*count]!
      let high := header[3+2*count]! / 16
      let low := header[3+2*count]! % 16
      if (first == 0 && last != 0) || first > last || last ≥ 64 then throw 10
      if first != 0 && count != 1 then throw 11
      if high != 0 && high != low+1 then throw 12
      return ⟨selectors,first,last,high,low⟩
    (result,next)

theorem readScanHeader_missingFrame (f : FrameHeader) (b p : Bool) (n : Nat) (empty : f.count = 0) :
    readScanHeader f b p n = (.error 1,f) := by simp [readScanHeader,empty]

inductive ScanEntropyError where
  | huffman (cause : HuffmanError)
  | input (cause : ByteError)
  | refine (cause : RefineError)
  | excessiveDC

private def decodeAC (h : DecoderHuffman) (s : Refinement) (zig stop shift : Nat) :
    Nat → Option ScanEntropyError × Refinement
  | 0 => (none,s)
  | fuel+1 =>
    if zig > stop then (none,s)
    else
      let (result,bits) := decodeHuffman h s.bits
      let s := { s with bits }
      match result with
      | .error e => (some (.huffman e),s)
      | .ok value =>
        let run := value/16
        let width := value%16
        if width != 0 then
          let i := zig+run
          if i > stop then (none,s)
          else
            let (result,bits) := receiveExtend s.bits width
            let s := { s with bits }
            match result with
            | .error e => (some (.input e),s)
            | .ok value =>
              let value := BitVec.ofInt 32 value <<< shift
              decodeAC h { s with block := s.block.set! unzig[i]! value } (i+1) stop shift fuel
        else if run == 15 then decodeAC h s (zig+16) stop shift fuel
        else
          let s := { s with eob := 2^run }
          let (result,bits) := if run == 0 then (.ok 0,s.bits) else decodeBits s.bits run
          let s := { s with bits }
          match result with
          | .error e => (some (.input e),s)
          | .ok extra => (none,{ s with eob := (s.eob ||| extra.toNat)-1 })

/-- Entropy processing for one block in the Go scan loop.
The returned predictor is signed 32-bit and is independent of the block's
successive approximation shift. -/
def decodeScanBlock (header : ScanHeader) (dcTable acTable : DecoderHuffman)
    (s : Refinement) (predictor : BitVec 32) :
    Option ScanEntropyError × Refinement × BitVec 32 :=
  if header.high != 0 then
    let (err,next) := refine acTable s header.first header.last ((1 : BitVec 32) <<< header.low)
    (err.map .refine,next,predictor)
  else
    let (err,s,predictor) :=
      if header.first != 0 then (none,s,predictor)
      else
        let (category,bits) := decodeHuffman dcTable s.bits
        let s := { s with bits }
        match category with
        | .error e => (some (.huffman e),s,predictor)
        | .ok width =>
          if width > 16 then (some .excessiveDC,s,predictor)
          else
            let (difference,bits) := receiveExtend s.bits width
            let s := { s with bits }
            match difference with
            | .error e => (some (.input e),s,predictor)
            | .ok difference =>
              let dc := predictor + BitVec.ofInt 32 difference
              (none,{ s with block := s.block.set! 0 (dc <<< header.low) },dc)
    if err.isSome then (err,s,predictor)
    else
      let zig := max 1 header.first
      if zig ≤ header.last && s.eob > 0 then (none,{ s with eob := s.eob-1 },predictor)
      else
        let (err,next) := decodeAC acTable s zig header.last header.low (header.last+1)
        (err,next,predictor)

structure ScanPlanePatch where
  component : Nat
  patch : ReconstructedBlock

structure ScanDecodeState where
  frame : FrameHeader
  baseline : Bool
  progressive : Bool
  interval : Nat
  eob : Nat
  huffman : Array DecoderHuffman
  quant : Array (Array (BitVec 32))
  layout : Option ImageLayout
  saved : Array (Option (Array (Array (BitVec 32))))
  patches : List ScanPlanePatch := []

private structure ScanRun where
  state : ScanDecodeState
  predictors : Array (BitVec 32) := Array.replicate 4 0
  blockCount : Nat := 0
  marker : Nat := 208

inductive ScanError where
  | header (code : Nat)
  | entropy (cause : ScanEntropyError)
  | restart (cause : RestartError)

private def scanBlock (header : ScanHeader) (mx my mxx : Nat) (layout : ImageLayout)
    (selector : ScanSelector) (j : Nat) (run : ScanRun) : Option ScanError × ScanRun :=
  let s := run.state
  let c := s.frame.components[selector.component]!
  let gridWidth := mxx*c.h
  let single := header.selectors.size == 1
  let x := if single then run.blockCount % gridWidth else c.h*mx+j%c.h
  let y := if single then run.blockCount / gridWidth else c.v*my+j/c.h
  let next := { run with blockCount := if single then run.blockCount+1 else run.blockCount }
  if single && (8*x ≥ s.frame.width || 8*y ≥ s.frame.height) then (none,next)
  else
    let index := y*gridWidth+x
    let saved := s.saved[selector.component]!.getD #[]
    let block := if s.progressive then saved[index]! else Array.replicate 64 0
    let (err,result,predictor) := decodeScanBlock header s.huffman[selector.dcTable]!
      s.huffman[4+selector.acTable]! ⟨s.frame.bits,block,s.eob⟩ run.predictors[selector.component]!
    let s := { s with frame := { s.frame with bits := result.bits }, eob := result.eob }
    let next := { next with state := s, predictors := run.predictors.set! selector.component predictor }
    if err.isSome then (err.map .entropy,next)
    else if s.progressive then
      (none,{ next with state := { s with saved := s.saved.set! selector.component (some (saved.set! index result.block)) } })
    else
      let stride := if selector.component == 0 then layout.yStride
                    else if selector.component == 3 then layout.blackStride else layout.cStride
      let (h,v) := if layout.flex then (c.expandH,c.expandV) else (1,1)
      let patch := reconstructBlock result.block s.quant[c.quant]! ⟨x,y,stride,h,v⟩
      (none,{ next with state := { s with patches := ⟨selector.component,patch⟩ :: s.patches } })

private def scanMCU (header : ScanHeader) (index mxx myy : Nat) (layout : ImageLayout)
    (run : ScanRun) : Option ScanError × ScanRun :=
  let (err,next) := header.selectors.foldl (fun (err,next) selector =>
    let c := next.state.frame.components[selector.component]!
    (List.range (c.h*c.v)).foldl (fun (err,next) j =>
      if err.isSome then (err,next)
      else scanBlock header (index%mxx) (index/mxx) mxx layout selector j next) (err,next)) (none,run)
  let s := next.state
  if err.isSome || s.interval == 0 || (index+1)%s.interval != 0 || index+1 == mxx*myy then (err,next)
  else
    let (err,window,bits) := readFull s.frame.bits (s.frame.scratch.extract 0 2)
    let (err,search) := if err.isSome then (err.map RestartError.input, ⟨bits,window[0]!,window[1]!⟩)
                        else findRST ⟨bits,window[0]!,window[1]!⟩ next.marker
    let scratch := #[search.first,search.second] ++ s.frame.scratch.extract 2 s.frame.scratch.size
    let frame := { s.frame with bits := search.bits, scratch }
    if err.isSome then (err.map .restart,{ next with state := { s with frame } })
    else
      let bits := { search.bits with accumulator := 0, count := 0, mask := 0 }
      (none,⟨{ s with frame := { frame with bits }, eob := 0 },Array.replicate 4 0,
              next.blockCount,208+(next.marker-207)%8⟩)

/-- Go 1.27.0 image/jpeg/scan.go:60–345, with finite reader input and
valid allocations. The patch list represents writes to initialized image planes. -/
def processSOS (s : ScanDecodeState) (length : Nat) : Option ScanError × ScanDecodeState :=
  let (header,frame) := readScanHeader s.frame s.baseline s.progressive length
  let s := { s with frame }
  match header with
  | .error e => (some (.header e),s)
  | .ok header =>
    let mxx := (frame.width+8*frame.maxH-1)/(8*frame.maxH)
    let myy := (frame.height+8*frame.maxV-1)/(8*frame.maxV)
    let factors := (frame.components.extract 0 frame.count).map (fun c => (c.h,c.v))
    let layout := s.layout.getD (makeImg ⟨frame.width,frame.height,mxx,myy,frame.maxH,frame.maxV,factors⟩)
    let saved := if !s.progressive then s.saved else
      header.selectors.foldl (fun saved selector =>
        if saved[selector.component]!.isSome then saved else
          let c := frame.components[selector.component]!
          saved.set! selector.component (some (Array.replicate (mxx*myy*c.h*c.v) (Array.replicate 64 0)))) s.saved
    let bits := { frame.bits with accumulator := 0, count := 0, mask := 0 }
    let s := { s with frame := { frame with bits }, layout := some layout, saved }
    let (err,run) := (List.range (mxx*myy)).foldl (fun (err,run) i =>
      if err.isSome then (err,run) else scanMCU header i mxx myy layout run) (none,⟨s,Array.replicate 4 0,0,208⟩)
    (err,run.state)

theorem processSOS_missingFrame (s : ScanDecodeState) (n : Nat) (empty : s.frame.count = 0) :
    processSOS s n = (some (.header 1),s) := by
  simp [processSOS,readScanHeader,empty]

end GoLean.Image.Jpeg
