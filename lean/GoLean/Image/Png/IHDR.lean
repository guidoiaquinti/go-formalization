import GoLean.Image.Png.Chunk

namespace GoLean.Image.Png

def cbPaletted (cb : Int) : Bool := 7 ≤ cb && cb ≤ 10
def cbTrueColor (cb : Int) : Bool := cb == 6 || cb == 14

private def colorCode : Nat → Nat → Nat
  | 1, 0 => 1 | 2, 0 => 2 | 4, 0 => 3 | 8, 0 => 4 | 16, 0 => 12
  | 1, 3 => 7 | 2, 3 => 8 | 4, 3 => 9 | 8, 3 => 10
  | 8, 2 => 6 | 16, 2 => 14
  | 8, 4 => 5 | 16, 4 => 13
  | 8, 6 => 11 | 16, 6 => 15
  | _, _ => 0

structure IHDRState where
  width : Nat := 0
  height : Nat := 0
  depth : Nat := 0
  cb : Nat := 0
  interlace : Nat := 0

private def signed32 (bytes : List Nat) : Int :=
  (BitVec.ofNat 32 (bytes.foldl (fun x b => 256 * x + b) 0)).toInt

/-- Go 1.27.0, src/image/png/reader.go:139–227.
The checksum accumulator starts with the IHDR type bytes. -/
def parseIHDRInto (initial : IHDRState) (nativeWidth length : Nat) (input : List Nat) :
    String × Nat × IHDRState := Id.run do
  if length != 13 then return ("length", 0, initial)
  if input.length < 13 then
    return (if input.isEmpty then "EOF" else "short", input.length, initial)
  let data := input.take 13
  if data[10]! != 0 then return ("compression", 13, initial)
  if data[11]! != 0 then return ("filter", 13, initial)
  if data[12]! > 1 then return ("interlace", 13, initial)
  let state := {initial with interlace := data[12]!}
  let width := signed32 (data.take 4)
  let height := signed32 ((data.drop 4).take 4)
  if width ≤ 0 || height ≤ 0 then return ("dimension", 13, state)
  let pixels := width * height
  let word := (BitVec.ofInt nativeWidth pixels).toInt
  let product := (BitVec.ofInt nativeWidth (8 * word)).toInt
  if word != pixels || word != product / 8 then return ("overflow", 13, state)
  let depth := data[8]!
  let cb := colorCode depth data[9]!
  let state := {state with depth, cb}
  if cb == 0 then return (s!"color:{depth}:{data[9]!}", 13, state)
  let (err, consumed) := verifyChecksum (chunkCRC ([73,72,68,82] ++ data)) (input.drop 13)
  return (err, 13 + consumed, {state with width := width.toNat, height := height.toNat})

def parseIHDR (nativeWidth length : Nat) (input : List Nat) : String × Nat × IHDRState :=
  parseIHDRInto {} nativeWidth length input

private def encoderFields : Nat → Nat × Nat
  | 4 => (8,0) | 6 => (8,2) | 7 => (1,3) | 8 => (2,3) | 9 => (4,3) | 10 => (8,3)
  | 11 => (8,6) | 12 => (16,0) | 14 => (16,2) | 15 => (16,6)
  | _ => (165,165)

/-- Go 1.27.0, src/image/png/writer.go:126–167.
Unsupported internal color codes preserve the prefilled depth and color bytes. -/
def writeIHDR (width height cb : Nat) : ChunkWriter :=
  let (depth, color) := encoderFields cb
  writeChunk {} [73,72,68,82] (be32 width ++ be32 height ++ [depth,color,0,0,0])

/-- Go 1.27.0, src/image/png/writer.go:565–578. -/
def levelToZlib : Int → Int
  | -1 => 0
  | -2 => 1
  | -3 => 9
  | _ => -1

theorem cbPaletted_boundary : cbPaletted 6 = false ∧ cbPaletted 7 = true := ⟨rfl,rfl⟩
theorem cbTrueColor_alpha : cbTrueColor 11 = false ∧ cbTrueColor 14 = true := ⟨rfl,rfl⟩
theorem parseIHDR_badLength (width length : Nat) (bytes : List Nat) (bad : length ≠ 13) :
    (parseIHDR width length bytes).1 = "length" := by simp [parseIHDR, parseIHDRInto, bad]
theorem writeIHDR_length (width height cb : Nat) :
    (writeIHDR width height cb).bytes.take 4 = [0,0,0,13] := by
  simp [writeIHDR, writeChunk, be32]
  cases cb <;> rfl
theorem levelToZlib_default : levelToZlib 0 = -1 := rfl

end GoLean.Image.Png
