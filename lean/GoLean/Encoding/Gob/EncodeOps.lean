import GoLean.Encoding.Gob.EncoderState
import GoLean.Math.Bits.Reversal

namespace GoLean.Encoding.Gob

structure EncodeCursor where
  bytes : EncBuffer
  fieldnum : Int
  sendZero : Bool

private def appendOp (state : EncodeCursor) (field : Option Int) (zero : Bool)
    (write : EncBuffer → EncBuffer) : EncodeCursor :=
  if zero && !state.sendZero then state
  else
    let (b,n) := encoderStateUpdate state.bytes state.fieldnum field
    {state with bytes := write b, fieldnum := n}

def encBool (s : EncodeCursor) (field : Option Int) (value : Bool) : EncodeCursor :=
  appendOp s field (!value) (fun b => encoderStateEncodeUint b (if value then 1 else 0))

def encInt (s : EncodeCursor) (field : Option Int) (value : Int) : EncodeCursor :=
  appendOp s field (value == 0) (fun b => encoderStateEncodeInt b value)

def encUint (s : EncodeCursor) (field : Option Int) (value : Nat) : EncodeCursor :=
  appendOp s field (value == 0) (fun b => encoderStateEncodeUint b value)

private def floatZero (bits : BitVec 64) : Bool := (bits &&& 0x7fffffffffffffff) == 0
private def floatWire (bits : BitVec 64) : Nat := (GoLean.Math.Bits.reverseBytes64 bits).toNat

def encFloat (s : EncodeCursor) (field : Option Int) (bits : BitVec 64) : EncodeCursor :=
  appendOp s field (floatZero bits) (fun b => encoderStateEncodeUint b (floatWire bits))

def encComplex (s : EncodeCursor) (field : Option Int) (real imag : BitVec 64) : EncodeCursor :=
  appendOp s field (floatZero real && floatZero imag) (fun b =>
    encoderStateEncodeUint (encoderStateEncodeUint b (floatWire real)) (floatWire imag))

def encUint8Array (s : EncodeCursor) (field : Option Int) (data : List Nat) : EncodeCursor :=
  appendOp s field data.isEmpty (fun b =>
    (encBufferWrite (encoderStateEncodeUint b data.length) data).1)

def encString (s : EncodeCursor) (field : Option Int) (data : List Nat) : EncodeCursor :=
  appendOp s field data.isEmpty (fun b =>
    encBufferWriteString (encoderStateEncodeUint b data.length) data)

def encStructTerminator (s : EncodeCursor) : EncodeCursor :=
  {s with bytes := encoderStateEncodeUint s.bytes 0}

theorem encBool_example : (encBool ⟨[9],-1,false⟩ (some 0) true).bytes = [9,1,1] := rfl
theorem encInt_example : (encInt ⟨[9],0,true⟩ none (-1)).bytes = [9,1] := rfl
theorem encUint_example : encUint ⟨[9],0,false⟩ (some 2) 0 = ⟨[9],0,false⟩ := rfl
theorem encFloat_example : (encFloat ⟨[9],0,true⟩ none 0).bytes = [9,0] := rfl
theorem encComplex_example : (encComplex ⟨[9],0,true⟩ none 0 0).bytes = [9,0,0] := rfl
theorem encUint8Array_example : (encUint8Array ⟨[9],0,true⟩ none [255]).bytes = [9,1,255] := rfl
theorem encString_example : (encString ⟨[9],0,true⟩ none [0,255]).bytes = [9,2,0,255] := rfl
theorem encStructTerminator_example (s : EncodeCursor) :
    (encStructTerminator s).fieldnum = s.fieldnum := rfl

end GoLean.Encoding.Gob
