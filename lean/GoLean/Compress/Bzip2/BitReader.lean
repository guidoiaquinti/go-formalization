namespace GoLean.Compress.Bzip2

structure BitReader where
  input : List Nat
  register : BitVec 64 := 0
  pending : Nat := 0
  err : Bool := false
  direct : Bool
  deriving Inhabited

/-- Go 1.27.0, src/compress/bzip2/bit_reader.go:25–31.
Direct denotes retaining an existing ByteReader rather than adapting a Reader. -/
def newBitReader (input : List Nat) (direct : Bool) : BitReader :=
  { input, direct }

private def read (width : Nat) (state : BitReader) : BitVec 64 × BitReader :=
  if width > state.pending then
    match _h : state.input with
    | [] => (0, {state with err := true})
    | byte :: rest =>
      read width { state with
        input := rest
        register := (state.register <<< 8) ||| BitVec.ofNat 64 byte
        pending := state.pending + 8 }
  else
    let shift := state.pending - width
    let mask := (BitVec.ofNat 64 1 <<< width) - 1
    ((state.register >>> shift) &&& mask, {state with pending := shift})
termination_by state.input.length
decreasing_by simp [_h]

/-- Go 1.27.0, src/compress/bzip2/bit_reader.go:36–66.
Input exhaustion represents io.ErrUnexpectedEOF. -/
def bitReaderReadBits64 (state : BitReader) (width : Nat) : BitVec 64 × BitReader :=
  read width state

def bitReaderReadBits (state : BitReader) (width intWidth : Nat) : Int × BitReader :=
  let (value, next) := bitReaderReadBits64 state width
  ((BitVec.ofNat intWidth value.toNat).toInt, next)

def bitReaderReadBit (state : BitReader) : Bool × BitReader :=
  let (value, next) := bitReaderReadBits state 1 64
  (value != 0, next)

def bitReaderErr (state : BitReader) : Bool := state.err

theorem newBitReader_emptyRegister (input : List Nat) (direct : Bool) :
    (newBitReader input direct).register = 0 ∧ (newBitReader input direct).pending = 0 := by
  exact ⟨rfl, rfl⟩

theorem bitReaderReadBits64_exhausted (direct : Bool) :
    (bitReaderReadBits64 (newBitReader [] direct) 1).2.err = true := by
  simp [bitReaderReadBits64, read, newBitReader]

theorem bitReaderReadBit_usesOne (state : BitReader) :
    (bitReaderReadBit state).2 = (bitReaderReadBits64 state 1).2 := rfl

theorem bitReaderReadBits_state (state : BitReader) (width intWidth : Nat) :
    (bitReaderReadBits state width intWidth).2 = (bitReaderReadBits64 state width).2 := rfl

theorem bitReaderErr_initial (input : List Nat) (direct : Bool) :
    bitReaderErr (newBitReader input direct) = false := rfl

end GoLean.Compress.Bzip2
