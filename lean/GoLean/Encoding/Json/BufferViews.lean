import GoLean.Encoding.Json.Flags

namespace GoLean.Encoding.Json.BufferViews

structure Slice where
  backing : Option (List Nat)
  length : Nat
  deriving DecidableEq

structure View where
  bytes : List Nat
  start : Nat
  capacity : Nat
  nilSlice : Bool
  deriving DecidableEq

private def view (buffer : Slice) (first last : Nat) : View :=
  let cells := buffer.backing.getD []
  ⟨(cells.drop first).take (last - first), first, cells.length - first, buffer.backing.isNone⟩

structure DecodeBuffer where
  storage : Slice
  base : BitVec 64
  previousStart : Nat
  previousEnd : Nat
  peek : Int
  reader : Nat
  deriving DecidableEq

structure EncodeBuffer where
  storage : Slice
  base : BitVec 64
  maxValue : Nat
  scratchCapacity : Nat
  deriving DecidableEq

/-- Go 1.27.0 encoding/json/jsontext/decode.go:261–272.
Reader mode 0 is nil, mode 1 is a bytes.Buffer, and mode 2 is another reader. -/
def invalidatePreviousRead (d : DecodeBuffer) : DecodeBuffer :=
  if d.reader == 2 && d.previousStart < d.previousEnd && d.previousStart < d.storage.length then
    let cells := d.storage.backing.map fun data => data.set d.previousStart 35
    { d with storage := { d.storage with backing := cells }, previousStart := d.previousEnd }
  else d

-- Go 1.27.0 encoding/json/jsontext/decode.go:275–284.
def needMore (d : DecodeBuffer) (pos : Int) : Bool := pos == Int.ofNat d.storage.length
def decodeOffsetAt (d : DecodeBuffer) (pos : Int) : BitVec 64 := d.base + BitVec.ofInt 64 pos
def decodePreviousOffsetStart (d : DecodeBuffer) : BitVec 64 := d.base + BitVec.ofNat 64 d.previousStart
def decodePreviousOffsetEnd (d : DecodeBuffer) : BitVec 64 := d.base + BitVec.ofNat 64 d.previousEnd
def previousBuffer (d : DecodeBuffer) : View := view d.storage d.previousStart d.previousEnd
def unreadBuffer (d : DecodeBuffer) : View := view d.storage d.previousEnd d.storage.length

private def trailingTokens : List (List Nat) :=
  [[110,117,108,108], [102,97,108,115,101], [116,114,117,101], [123], [125], [91], [93]]

/-- Go 1.27.0 encoding/json/jsontext/decode.go:290–307. -/
def previousTokenOrValue (d : DecodeBuffer) : Option View :=
  let current := previousBuffer d
  if d.peek > 0 || current.bytes.head? == some 35 then none
  else if !current.bytes.isEmpty then some current
  else
    let consumed := (view d.storage 0 d.previousEnd).bytes
    match trailingTokens.find? (fun token => token.reverse.isPrefixOf consumed.reverse) with
    | none => some (view d.storage 0 d.previousEnd)
    | some token => some (view d.storage (d.previousEnd - token.length) d.previousEnd)

-- Go 1.27.0 encoding/json/jsontext/decode.go:1136–1157.
def inputOffset := decodePreviousOffsetEnd
def decoderUnreadBuffer := unreadBuffer

-- Go 1.27.0 encoding/json/jsontext/encode.go:225–227,900–902.
def encodeOffsetAt (e : EncodeBuffer) (pos : Int) : BitVec 64 := e.base + BitVec.ofInt 64 pos
def encodePreviousOffsetEnd (e : EncodeBuffer) : BitVec 64 := e.base + BitVec.ofNat 64 e.storage.length
def unflushedBuffer (e : EncodeBuffer) : View := view e.storage 0 e.storage.length
def outputOffset := encodePreviousOffsetEnd

/-- Go 1.27.0 encoding/json/jsontext/encode.go:919–930.
Treats the scratch buffer as an independent zero-length storage view. -/
def availableBuffer (e : EncodeBuffer) : Nat × Bool :=
  let required := 2^((e.maxValue ||| 63).log2 + 1)
  (max required e.scratchCapacity, required ≤ e.scratchCapacity)

structure OptionCell where
  slot : Nat
  flags : Flags
  limits : Int × Int

-- Go 1.27.0 encoding/json/jsontext/decode.go:165–169 and encode.go:140–144.
-- The returned handle names the existing embedded options cell.
def decoderOptions (cell : OptionCell) := cell
def decoderStateOptions (cell : OptionCell) := cell
def encoderOptions (cell : OptionCell) := cell
def encoderStateOptions (cell : OptionCell) := cell

theorem invalidatePreviousRead_noReader (d : DecodeBuffer) (nil : d.reader = 0) :
    invalidatePreviousRead d = d := by simp [invalidatePreviousRead, nil]

theorem needMore_atEnd (d : DecodeBuffer) : needMore d (Int.ofNat d.storage.length) = true := by
  simp [needMore]

theorem decodeOffsetAt_zero (d : DecodeBuffer) : decodeOffsetAt d 0 = d.base := by simp [decodeOffsetAt]
theorem decodePreviousOffsetStart_sum (d : DecodeBuffer) :
    decodePreviousOffsetStart d = d.base + BitVec.ofNat 64 d.previousStart := rfl
theorem decodePreviousOffsetEnd_sum (d : DecodeBuffer) :
    decodePreviousOffsetEnd d = d.base + BitVec.ofNat 64 d.previousEnd := rfl

theorem previousBuffer_start (d : DecodeBuffer) : (previousBuffer d).start = d.previousStart := rfl
theorem unreadBuffer_start (d : DecodeBuffer) : (unreadBuffer d).start = d.previousEnd := rfl

theorem previousTokenOrValue_peek (d : DecodeBuffer) (peek : 0 < d.peek) :
    previousTokenOrValue d = none := by simp [previousTokenOrValue, peek]

theorem inputOffset_same (d : DecodeBuffer) : inputOffset d = decodePreviousOffsetEnd d := rfl
theorem decoderUnreadBuffer_same (d : DecodeBuffer) : decoderUnreadBuffer d = unreadBuffer d := rfl
theorem encodeOffsetAt_zero (e : EncodeBuffer) : encodeOffsetAt e 0 = e.base := by simp [encodeOffsetAt]
theorem encodePreviousOffsetEnd_sum (e : EncodeBuffer) :
    encodePreviousOffsetEnd e = e.base + BitVec.ofNat 64 e.storage.length := rfl
theorem unflushedBuffer_prefix (e : EncodeBuffer) :
    (unflushedBuffer e).bytes = (e.storage.backing.getD []).take e.storage.length := rfl
theorem outputOffset_same (e : EncodeBuffer) : outputOffset e = encodePreviousOffsetEnd e := rfl
theorem availableBuffer_capacity (e : EncodeBuffer) :
    e.scratchCapacity ≤ (availableBuffer e).1 := Nat.le_max_right _ _

theorem decoderOptions_slot (cell : OptionCell) : (decoderOptions cell).slot = cell.slot := rfl
theorem decoderStateOptions_slot (cell : OptionCell) : (decoderStateOptions cell).slot = cell.slot := rfl
theorem encoderOptions_slot (cell : OptionCell) : (encoderOptions cell).slot = cell.slot := rfl
theorem encoderStateOptions_slot (cell : OptionCell) : (encoderStateOptions cell).slot = cell.slot := rfl

end GoLean.Encoding.Json.BufferViews
