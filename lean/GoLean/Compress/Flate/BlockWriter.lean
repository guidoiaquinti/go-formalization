import GoLean.Compress.Flate.BlockSize
import GoLean.Compress.Flate.CodegenTables
import GoLean.Compress.Flate.DynamicHeader
import GoLean.Compress.Flate.Histogram
import GoLean.Compress.Flate.HuffmanGeneration
import GoLean.Compress.Flate.StoredSize
import GoLean.Compress.Flate.TokenEstimate
import GoLean.Compress.Flate.TokenState
import GoLean.Compress.Flate.TokenWriter

namespace GoLean.Compress.Flate.BlockWriter

open BitWriter
open HuffmanGeneration (Encoder)

abbrev Bytes := Array Nat

structure State where
  core : Writer
  wroteHuffman : Bool
  penalty : Nat
  literal : Encoder
  temporary : Encoder
  distance : Encoder
  codegen : Encoder
  literalFreq : List UInt16
  distanceFreq : List UInt16
  codegenFreq : List Nat
  codegenBytes : List Nat

private def emptyEncoder (size : Nat) : Encoder :=
  ⟨Array.replicate size 0,Array.replicate 17 0,Array.replicate 287 {}⟩

def fresh (sink penalty : Nat) : State :=
  ⟨(DynamicHeader.newHuffmanBitWriter sink).core,false,penalty,emptyEncoder 286,
    emptyEncoder 286,emptyEncoder 30,emptyEncoder 19,
    List.replicate 289 0,List.replicate 32 0,List.replicate 19 0,List.replicate 317 0⟩

private def closePrevious (s : State) : State :=
  if s.core.previous == 0 then s
  else { s with core := { writeCode s.core s.literal.codes[256]! with previous := 0 } }

private def asBits (freq : List UInt16) : List (BitVec 16) := freq.map (BitVec.ofNat 16 ∘ UInt16.toNat)

private def histogramOf (s : State) : BlockSize.Histogram :=
  ⟨asBits s.literalFreq,asBits s.distanceFreq,s.codegenFreq.map (BitVec.ofNat 16)⟩

private def encoders (s : State) : BlockSize.Encoders :=
  ⟨s.literal.codes.toList,s.distance.codes.toList,s.codegen.codes.toList⟩

private def fixedLiteral : Array HCode := generateFixedLiteralEncoding.codes.toArray
private def fixedDistance : Array HCode := generateFixedOffsetEncoding.codes.toArray

private def index (s : State) (t : TokenState) : State × Nat × Nat :=
  let tables := writerIndexTokens t (s.literalFreq[288]?.getD 0)
  ({ s with literalFreq := tables.literals, distanceFreq := tables.offsets },
    tables.literalCount,tables.offsetCount)

private def generateEncoders (s : State) : State :=
  let l := s.literalFreq.map UInt16.toNat
  let d := s.distanceFreq.map UInt16.toNat
  let (literal,distance) := (HuffmanGeneration.writerGenerate s.literal s.distance l d).toOption.getD
    (s.literal,s.distance)
  { s with literal,distance,core := { s.core with eob := literal.codes[256]! } }

private def generateHeader (s : State) (literals offsets : Nat) (distance : Array HCode) : State :=
  let lengths := fun (codes : Array HCode) (n : Nat) =>
    (codes.extract 0 n).toList.map (hCodeLen · |>.toNat)
  let table := CodegenTables.generateCodegen (lengths s.literal.codes literals)
    (lengths distance offsets) s.codegenBytes
  let codegen := (HuffmanGeneration.generate s.codegen table.frequencies 7).toOption.getD s.codegen
  { s with codegen,codegenFreq := table.frequencies,codegenBytes := table.buffer }

private def headerPairs : List Nat → List (Nat × Nat)
  | [] => []
  | symbol :: tail =>
    if symbol == 255 then []
    else if symbol ≥ 16 then
      match tail with | [] => [] | x :: xs => (symbol,x) :: headerPairs xs
    else (symbol,0) :: headerPairs tail

private def dynamicHeader (s : State) (literals offsets count : Nat) (eof : Bool) : State :=
  let core := DynamicHeader.writeDynamicHeader s.core literals offsets count eof
    s.codegen.codes (headerPairs s.codegenBytes)
  { s with core }

private def fixedHeader (s : State) (eof : Bool) : State :=
  { s with core := writeFixedHeader s.core eof }

private def store (s : State) (input : Option Bytes) (eof : Bool) : State :=
  let input := input.getD #[]
  { s with core := writeBytes (writeStoredHeader s.core (BitVec.ofNat 16 input.size) eof) input }

private def tokenSlice (t : TokenState) : List (BitVec 32) :=
  (List.range t.n.toNat).map fun i => BitVec.ofNat 32 (t.backing i).toNat

private def emit (s : State) (t : TokenState) (literals offsets : Array HCode) : State × TokenState :=
  ({ s with core := TokenWriter.writeTokens s.core (tokenSlice t) literals offsets },t)

private def headerCost (s : State) : Nat :=
  match (headerSize ((histogramOf s).codegen) s.codegen.codes.toList).1 with
  | .value n => n
  | _ => 0

private def storageCost (input : Option Bytes) := storedSize (input.map Array.size)

/-- Go 1.27.0 compress/flate/huffman_bit_writer.go:572.
Compares fixed, dynamic and stored block costs before emitting the chosen format. -/
def writeBlock (s : State) (t : TokenState) (eof : Bool) (input : Option Bytes) :
    State × TokenState :=
  if s.core.error != 0 then (s,t) else
    let t := tokensAddEOB t
    let (s,literals,offsets) := index (closePrevious s) t
    let s := generateEncoders s
    let (stored,storable) := storageCost input
    let extra := if storable then BlockSize.extraBitSize 64 (histogramOf s) else 0
    let baseline := if t.n.toNat < 250 then (BlockSize.fixedSize (histogramOf s) extra).toNat
                    else 2147483647
    let s := generateHeader s literals offsets s.distance.codes
    let (dynamic,count) := BlockSize.dynamicSize (histogramOf s) (encoders s) extra
    if storable && stored ≤ min baseline dynamic.toNat then (store s input eof,t)
    else if dynamic.toNat < baseline then
      emit (dynamicHeader s literals offsets count eof) t s.literal.codes s.distance.codes
    else emit (fixedHeader s eof) t fixedLiteral fixedDistance

private def canReuse (s : State) (t : TokenState) : Bool :=
  let lits := (List.range 256).map (fun i => (⟨0,i,(t.literalHist i).toNat,s.literal.codes[i]!⟩ : CodegenTables.Symbol))
  let lengths := (List.range 30).map (fun i =>
    (⟨1,i,(t.extraHist i).toNat,s.literal.codes[256+i]!⟩ : CodegenTables.Symbol))
  let offs := (List.range 30).map (fun i => (⟨1,i,(t.offsetHist i).toNat,s.distance.codes[i]!⟩ : CodegenTables.Symbol))
  CodegenTables.canReuse (offs ++ lengths ++ lits)

private def estimate (t : TokenState) (fused : Bool) : Nat :=
  let counts := fun (f : Nat → UInt16) (n : Nat) => asBits ((List.range n).map f)
  TokenEstimate.estimatedBits fused (BitVec.ofNat 16 t.n.toNat) t.nFilled
    (counts t.literalHist 256) (counts t.extraHist 32) (counts t.offsetHist 32)

private def fixedTokens (s : State) (t : TokenState) (eof sync : Bool) : State × TokenState :=
  emit (fixedHeader s eof) (if sync then t else tokensAddEOB t) fixedLiteral fixedDistance

/-- Go 1.27.0 compress/flate/huffman_bit_writer.go:636.
May continue a compatible open dynamic block or encode a new block. The
bounded domain supplies nonempty token batches or a synchronization marker. -/
def writeBlockDynamic (s : State) (t : TokenState) (eof : Bool) (input : Option Bytes)
    (sync fused : Bool) : State × TokenState := Id.run do
  if s.core.error != 0 then return (s,t)
  let sync := sync || eof
  let t := if sync then tokensAddEOB t
    else { t with extraHist := fun i => if i == 0 then 1 else t.extraHist i }
  let mut s := s
  if (s.wroteHuffman || eof) && s.core.previous > 0 then
    s := { closePrevious s with wroteHuffman := false }
  if s.core.previous > 0 && !canReuse s t then
    s := closePrevious s
  let (indexed,literals,offsets) := index s t
  s := indexed
  let (stored,storable) := storageCost input
  let extra := if storable || s.core.previous > 0 then BlockSize.extraBitSize 64 (histogramOf s) else 0
  if s.core.previous > 0 then
    let estimate := s.core.previous + estimate t fused
    let newSize := estimate + (hCodeLen s.literal.codes[256]!).toNat + (estimate >>> s.penalty)
    let reused := (BlockSize.dynamicReuseSize 64 (histogramOf s) (encoders s) + extra).toNat
    let size := min newSize reused
    if newSize < reused then
      s := closePrevious s
    if t.n.toNat < 250 && (BlockSize.fixedSize (histogramOf s) extra).toNat + 7 < size then
      if storable && stored ≤ size then return (store s input eof,t)
      return fixedTokens s t eof sync
    if storable && stored ≤ size then return (store s input eof,t)
  if s.core.previous == 0 then
    s := generateEncoders { s with literalFreq := s.literalFreq.set 256 1 }
    s := generateHeader s literals offsets s.distance.codes
    let (dynamic,count) := BlockSize.dynamicSize (histogramOf s) (encoders s) extra
    let fixed := (BlockSize.fixedSize (histogramOf s) extra).toNat
    if t.n.toNat < 250 && fixed ≤ dynamic.toNat then
      if storable && stored ≤ fixed then return (store s input eof,t)
      return fixedTokens s t eof sync
    if storable && stored ≤ dynamic.toNat then return (store s input eof,t)
    s := dynamicHeader s literals offsets count eof
    if !sync then s := { s with core := { s.core with previous := headerCost s } }
    s := { s with wroteHuffman := false }
  if sync then s := { s with core := { s.core with previous := 0 } }
  return emit s t s.literal.codes s.distance.codes

private def needStore (input : Bytes) (frequency : List UInt16) : Bool :=
  let variance := (frequency.take 256).foldl (fun acc n =>
    let d := Int.ofNat (n.toNat*256) - Int.ofNat input.size
    acc + d.natAbs*d.natAbs) 0
  variance < input.size * 2 * 256^2

private def directSize (encoder : Encoder) (freq : List UInt16) : Nat :=
  match canEncodeLen 64 (some encoder.codes.toList) (asBits freq) with
  | .value n => n
  | _ => 2147483647

private def spill (w : Writer) (count : Nat) : Writer :=
  let buffer := (List.range 8).foldl (fun buf i =>
    buf.set! (w.nbytes+i) ((w.bits >>> (8*i)).toNat%256)) w.buffer
  { w with
    buffer
    bits := w.bits >>> ((8*count)%64)
    nbits := w.nbits - UInt8.ofNat (8*count)
    nbytes := w.nbytes+count }

private def flushLocal (w : Writer) : Except Writer Writer :=
  if w.nbytes < 246 then .ok w
  else if w.error != 0 then .error w
  else .ok { write w (w.buffer.extract 0 w.nbytes) with nbytes := 0 }

private def putCode (w : Writer) (code : HCode) : Writer :=
  { w with
    bits := w.bits ||| (hCodeCode64 code <<< (w.nbits.toNat%64))
    nbits := w.nbits + UInt8.ofNat (hCodeLen code).toNat }

private def writeLiteralTail (codes : Array HCode) (w : Writer) (byte : Nat) :
    Except Writer Writer := do
  let w ← if w.nbits ≥ 48 then flushLocal (spill w 6) else pure w
  return putCode w codes[byte]!

private def writeLiteralRuns (codes : Array HCode) : List Nat → Writer → Except Writer Writer
  | a :: b :: c :: d :: more, w => do
    let w ← flushLocal (if w.nbits ≥ 8 then spill w (w.nbits.toNat/8) else w)
    let w := putCode (putCode (putCode w codes[a]!) codes[b]!) codes[c]!
    writeLiteralRuns codes (d::more) w
  | tail, w => tail.foldlM (writeLiteralTail codes) w

private def literalOffset : Array HCode := #[newHCode 0 1]

/-- Go 1.27.0 compress/flate/huffman_bit_writer.go:964.
Compares literal-only compression and stored output. The three-literal
loop retains its local counters on a later sticky writer failure. -/
def writeBlockHuff (s : State) (eof : Bool) (input : Option Bytes) (sync : Bool) : State := Id.run do
  if s.core.error != 0 then return s
  let bytes := input.getD #[]
  let frequency := (histogram (bytes.map UInt8.ofNat) (Array.replicate 289 0)).backing.toList
  let mut s := { s with
    literalFreq := frequency
    distanceFreq := if s.wroteHuffman then s.distanceFreq else List.replicate 32 0 }
  let (stored,storable) := storageCost input
  if storable && bytes.size > 1024 && needStore bytes frequency then return store s input eof
  let freq := frequency.set 256 1
  let temp := (HuffmanGeneration.generate s.temporary (freq.take 257 |>.map UInt16.toNat) 15).toOption.getD s.temporary
  s := { s with literalFreq := freq,temporary := temp }
  let plain := directSize temp (freq.take 257)
  let header := if s.core.previous == 0 then 560 else s.core.previous
  let cost := if plain < 2147483647 then plain+header+((plain+header) >>> s.penalty) else plain
  if storable && stored ≤ cost then return store s input eof
  if s.core.previous > 0 && cost < directSize s.literal (freq.take 256) then
    s := closePrevious s
  if s.core.previous == 0 then
    let next := { s with
      literal := s.temporary
      temporary := s.literal
      core := { s.core with eob := s.temporary.codes[256]! } }
    s := generateHeader next 257 1 literalOffset
    s := dynamicHeader s 257 1 (codegens (histogramOf s).codegen) eof
    s := { s with wroteHuffman := true,core := { s.core with previous := headerCost s } }
  match writeLiteralRuns s.literal.codes bytes.toList s.core with
  | .error w =>
    let core := { w with bits := s.core.bits,nbits := s.core.nbits,nbytes := s.core.nbytes }
    return { s with core }
  | .ok w =>
    let w := if w.nbits ≥ 48 then flushBits w else w
    if eof || sync then
      let core := { writeCode w s.literal.codes[256]! with previous := 0 }
      return { s with core,wroteHuffman := false }
    return { s with core := w }

theorem writeBlock_sticky (s : State) (t : TokenState) (eof : Bool) (input : Option Bytes)
    (failed : s.core.error ≠ 0) : writeBlock s t eof input = (s,t) := by
  simp [writeBlock,failed]

theorem writeBlockDynamic_sticky (s : State) (t : TokenState) (eof : Bool)
    (input : Option Bytes) (sync fused : Bool) (failed : s.core.error ≠ 0) :
    writeBlockDynamic s t eof input sync fused = (s,t) := by
  simp [writeBlockDynamic,failed]

theorem writeBlockHuff_sticky (s : State) (eof : Bool) (input : Option Bytes) (sync : Bool)
    (failed : s.core.error ≠ 0) : writeBlockHuff s eof input sync = s := by
  simp [writeBlockHuff,failed]

end GoLean.Compress.Flate.BlockWriter
