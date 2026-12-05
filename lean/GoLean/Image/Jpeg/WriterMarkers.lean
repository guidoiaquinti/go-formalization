namespace GoLean.Image.Jpeg

structure HuffmanSpec where
  counts : List Nat
  symbols : List Nat

-- Default tables from Go 1.27.0, src/image/jpeg/writer.go:107–173.
def defaultHuffmanSpecs : List HuffmanSpec := [
  ⟨[0, 1, 5, 1, 1, 1, 1, 1, 1, 0, 0, 0, 0, 0, 0, 0], [
    0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11
  ]⟩,
  ⟨[0, 2, 1, 3, 3, 2, 4, 3, 5, 5, 4, 4, 0, 0, 1, 125], [
    0x01, 0x02, 0x03, 0x00, 0x04, 0x11, 0x05, 0x12, 0x21, 0x31, 0x41, 0x06,
    0x13, 0x51, 0x61, 0x07, 0x22, 0x71, 0x14, 0x32, 0x81, 0x91, 0xa1, 0x08,
    0x23, 0x42, 0xb1, 0xc1, 0x15, 0x52, 0xd1, 0xf0, 0x24, 0x33, 0x62, 0x72,
    0x82, 0x09, 0x0a, 0x16, 0x17, 0x18, 0x19, 0x1a, 0x25, 0x26, 0x27, 0x28,
    0x29, 0x2a, 0x34, 0x35, 0x36, 0x37, 0x38, 0x39, 0x3a, 0x43, 0x44, 0x45,
    0x46, 0x47, 0x48, 0x49, 0x4a, 0x53, 0x54, 0x55, 0x56, 0x57, 0x58, 0x59,
    0x5a, 0x63, 0x64, 0x65, 0x66, 0x67, 0x68, 0x69, 0x6a, 0x73, 0x74, 0x75,
    0x76, 0x77, 0x78, 0x79, 0x7a, 0x83, 0x84, 0x85, 0x86, 0x87, 0x88, 0x89,
    0x8a, 0x92, 0x93, 0x94, 0x95, 0x96, 0x97, 0x98, 0x99, 0x9a, 0xa2, 0xa3,
    0xa4, 0xa5, 0xa6, 0xa7, 0xa8, 0xa9, 0xaa, 0xb2, 0xb3, 0xb4, 0xb5, 0xb6,
    0xb7, 0xb8, 0xb9, 0xba, 0xc2, 0xc3, 0xc4, 0xc5, 0xc6, 0xc7, 0xc8, 0xc9,
    0xca, 0xd2, 0xd3, 0xd4, 0xd5, 0xd6, 0xd7, 0xd8, 0xd9, 0xda, 0xe1, 0xe2,
    0xe3, 0xe4, 0xe5, 0xe6, 0xe7, 0xe8, 0xe9, 0xea, 0xf1, 0xf2, 0xf3, 0xf4,
    0xf5, 0xf6, 0xf7, 0xf8, 0xf9, 0xfa
  ]⟩,
  ⟨[0, 3, 1, 1, 1, 1, 1, 1, 1, 1, 1, 0, 0, 0, 0, 0], [
    0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11
  ]⟩,
  ⟨[0, 2, 1, 2, 4, 4, 3, 4, 7, 5, 4, 4, 0, 1, 2, 119], [
    0x00, 0x01, 0x02, 0x03, 0x11, 0x04, 0x05, 0x21, 0x31, 0x06, 0x12, 0x41,
    0x51, 0x07, 0x61, 0x71, 0x13, 0x22, 0x32, 0x81, 0x08, 0x14, 0x42, 0x91,
    0xa1, 0xb1, 0xc1, 0x09, 0x23, 0x33, 0x52, 0xf0, 0x15, 0x62, 0x72, 0xd1,
    0x0a, 0x16, 0x24, 0x34, 0xe1, 0x25, 0xf1, 0x17, 0x18, 0x19, 0x1a, 0x26,
    0x27, 0x28, 0x29, 0x2a, 0x35, 0x36, 0x37, 0x38, 0x39, 0x3a, 0x43, 0x44,
    0x45, 0x46, 0x47, 0x48, 0x49, 0x4a, 0x53, 0x54, 0x55, 0x56, 0x57, 0x58,
    0x59, 0x5a, 0x63, 0x64, 0x65, 0x66, 0x67, 0x68, 0x69, 0x6a, 0x73, 0x74,
    0x75, 0x76, 0x77, 0x78, 0x79, 0x7a, 0x82, 0x83, 0x84, 0x85, 0x86, 0x87,
    0x88, 0x89, 0x8a, 0x92, 0x93, 0x94, 0x95, 0x96, 0x97, 0x98, 0x99, 0x9a,
    0xa2, 0xa3, 0xa4, 0xa5, 0xa6, 0xa7, 0xa8, 0xa9, 0xaa, 0xb2, 0xb3, 0xb4,
    0xb5, 0xb6, 0xb7, 0xb8, 0xb9, 0xba, 0xc2, 0xc3, 0xc4, 0xc5, 0xc6, 0xc7,
    0xc8, 0xc9, 0xca, 0xd2, 0xd3, 0xd4, 0xd5, 0xd6, 0xd7, 0xd8, 0xd9, 0xda,
    0xe2, 0xe3, 0xe4, 0xe5, 0xe6, 0xe7, 0xe8, 0xe9, 0xea, 0xf2, 0xf3, 0xf4,
    0xf5, 0xf6, 0xf7, 0xf8, 0xf9, 0xfa
  ]⟩
]

/-- Go 1.27.0, src/image/jpeg/writer.go:181–199. Counts and symbols agree. -/
def huffmanLUTInit (spec : HuffmanSpec) : Array Nat :=
  let size := spec.symbols.foldl max 0 + 1
  let (table, _, _) := spec.counts.zipIdx.foldl (fun (table, code, symbols) (count, level) =>
    let active := symbols.take count
    let table := active.zipIdx.foldl (fun table (symbol, offset) =>
      table.set! symbol (((level+1) <<< 24) ||| (code+offset))) table
    (table, (code+count) <<< 1, symbols.drop count)) (Array.replicate size 0, 0, spec.symbols)
  table

def initHuffmanLUTs : List (Array Nat) := defaultHuffmanSpecs.map huffmanLUTInit

structure MarkerWriter where
  bytes : List Nat := []
  attempts : Nat := 0
  failure : Nat := 0
  err : Bool := false
  bits : BitVec 32 := 0
  buffered : Nat := 0

private def sink (state : MarkerWriter) (data : List Nat) : MarkerWriter :=
  if state.err then state
  else
    let n := state.attempts + 1
    if n == state.failure then {state with attempts := n, err := true}
    else {state with attempts := n, bytes := state.bytes ++ data}

def encoderWrite (state : MarkerWriter) (data : List Nat) : MarkerWriter := sink state data
def encoderWriteByte (state : MarkerWriter) (byte : Nat) : MarkerWriter := sink state [byte]
def encoderFlush (state : MarkerWriter) : MarkerWriter := sink state []

private def be16 (n : Int) : List Nat := [((n / 256) % 256).toNat, (n % 256).toNat]

/-- Go 1.27.0, src/image/jpeg/writer.go:296–303. -/
def writeMarkerHeader (state : MarkerWriter) (marker : Nat) (size : Int) : MarkerWriter :=
  encoderWrite state ([255,marker] ++ be16 size)

def writeDQT (state : MarkerWriter) (first second : List Nat) : MarkerWriter :=
  let state := writeMarkerHeader state 219 132
  let state := encoderWrite (encoderWriteByte state 0) first
  encoderWrite (encoderWriteByte state 1) second

def writeSOF0 (state : MarkerWriter) (width height : Int) (components : Nat) : MarkerWriter :=
  let state := writeMarkerHeader state 192 (Int.ofNat (8+3*components))
  let fields := if components == 1 then [1,17,0] else [1,34,0,2,17,1,3,17,1]
  encoderWrite state ([8] ++ be16 height ++ be16 width ++ [components] ++ fields)

def writeDHT (state : MarkerWriter) (components : Nat) : MarkerWriter :=
  let specs := defaultHuffmanSpecs.take (if components == 1 then 2 else 4)
  let length := specs.foldl (fun sum table => sum + 17 + table.symbols.length) 2
  let state := writeMarkerHeader state 196 (Int.ofNat length)
  specs.zipIdx.foldl (fun writer (table,i) =>
    let id := if i % 2 == 0 then i/2 else 16+i/2
    encoderWrite (encoderWrite (encoderWriteByte writer id) table.counts) table.symbols) state

private def sendBits (state : MarkerWriter) (bits : BitVec 32) (buffered : Nat) :
    Nat → MarkerWriter
  | 0 => {state with bits, buffered}
  | fuel + 1 =>
    if buffered < 8 then {state with bits, buffered}
    else
      let byte := (bits >>> 24).toNat
      let out := encoderWriteByte state byte
      let out := if byte == 255 then encoderWriteByte out 0 else out
      sendBits out (bits <<< 8) (buffered-8) fuel

/-- Go 1.27.0, src/image/jpeg/writer.go:254–268. Width is at most 16,
and at most seven bits are buffered on entry. -/
def emit (state : MarkerWriter) (bits : Nat) (width : Nat) : MarkerWriter :=
  let total := width + state.buffered
  let word := (BitVec.ofNat 32 bits <<< (32-total)) ||| state.bits
  sendBits state word total 3

theorem huffmanLUTInit_empty : huffmanLUTInit ⟨[],[]⟩ = #[0] := rfl
theorem initHuffmanLUTs_count : initHuffmanLUTs.length = 4 := rfl
theorem encoderWrite_sticky (s : MarkerWriter) (bytes : List Nat) (bad : s.err = true) :
    encoderWrite s bytes = s := by simp [encoderWrite, sink, bad]
theorem encoderWriteByte_sticky (s : MarkerWriter) (byte : Nat) (bad : s.err = true) :
    encoderWriteByte s byte = s := by simp [encoderWriteByte, sink, bad]
theorem encoderFlush_sticky (s : MarkerWriter) (bad : s.err = true) :
    encoderFlush s = s := by simp [encoderFlush, sink, bad]
theorem writeMarkerHeader_sticky (s : MarkerWriter) (marker : Nat) (size : Int) (bad : s.err = true) :
    writeMarkerHeader s marker size = s := by simp [writeMarkerHeader, encoderWrite_sticky s _ bad]
theorem writeDQT_sticky (s : MarkerWriter) (a b : List Nat) (bad : s.err = true) :
    writeDQT s a b = s := by simp [writeDQT, writeMarkerHeader_sticky s _ _ bad,
      encoderWriteByte_sticky s _ bad, encoderWrite_sticky s _ bad]
theorem writeSOF0_sticky (s : MarkerWriter) (w h : Int) (n : Nat) (bad : s.err = true) :
    writeSOF0 s w h n = s := by simp [writeSOF0, writeMarkerHeader_sticky s _ _ bad, encoderWrite_sticky s _ bad]
set_option maxRecDepth 8192 in
theorem writeDHT_gray_length : (writeDHT {} 1).bytes.take 4 = [255,196,0,210] := by decide
theorem emit_stuffing : (emit {} 255 8).bytes = [255,0] := rfl

end GoLean.Image.Jpeg
