import GoLean.Encoding.Gob.EncodeOps

namespace GoLean.Encoding.Gob

def encoderEncodeSingle (b : EncBuffer) (value : Option Int) : EncBuffer :=
  match value with
  | none => b
  | some n => (encInt ⟨b,0,true⟩ (some 0) n).bytes

def encoderEncodeStruct (b : EncBuffer) (a : Int) (ptr : Option Int) (c : Int) : EncBuffer :=
  let first := encInt ⟨b,-1,false⟩ (some 0) a
  let second := match ptr with
    | none => first
    | some n => encInt first (some 1) n
  (encStructTerminator (encInt second (some 2) c)).bytes

def encodeReflectValue (b : EncBuffer) (value : Option Int) (sendZero : Bool) :
    Except String EncBuffer :=
  match value with
  | none => .error "nil"
  | some n => .ok (encInt ⟨b,-1,sendZero⟩ none n).bytes

def encoderEncodeArray (b : EncBuffer) (values : List (Option Int)) :
    EncBuffer × Bool :=
  let out := encoderStateEncodeUint b values.length
  values.foldl (fun (buffer, failed) v =>
    if failed then (buffer, true)
    else match encodeReflectValue buffer v true with
      | .ok next => (next,false)
      | .error _ => (buffer,true)) (out,false)

/-- Canonical map projection in the caller's key order. -/
def encoderEncodeMap (b : EncBuffer) (entries : List (Int × Int)) : EncBuffer :=
  entries.foldl (fun buffer (key,value) =>
    encoderStateEncodeInt (encoderStateEncodeInt buffer key) value)
    (encoderStateEncodeUint b entries.length)

theorem encoderEncodeSingle_zero : encoderEncodeSingle [] (some 0) = [0,0] := rfl
theorem encoderEncodeStruct_omits : encoderEncodeStruct [] 0 none 2 = [3,4,0] := rfl
theorem encodeReflectValue_nil : encodeReflectValue [] none true = .error "nil" := rfl
theorem encoderEncodeArray_zero : encoderEncodeArray [] [some 0] = ([1,0],false) := rfl
theorem encoderEncodeMap_example : encoderEncodeMap [] [(-1,5)] = [1,1,10] := rfl

end GoLean.Encoding.Gob
