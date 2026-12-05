import GoLean.Encoding.Gob.EncodeBuffer

namespace GoLean.Encoding.Gob

structure WriteMessageResult where
  attempted : List Nat
  nextBuffer : List Nat
  firstError : Nat

def encoderWriteMessage (payload : List Nat) (prior sinkError : Nat) : WriteMessageResult :=
  ⟨encoderStateEncodeUint [] payload.length ++ payload, List.replicate 9 0,
    if prior == 0 then sinkError else prior⟩

inductive EntryScalar
  | signed (value : Int)
  | unsigned (value : Nat)
  | boolean (value : Bool)

private def scalarMessage : EntryScalar → List Nat
  | .signed value => encoderStateEncodeInt [4,0] value
  | .unsigned value => encoderStateEncodeUint [6,0] value
  | .boolean value => [2,0,if value then 1 else 0]

/-- Result of encoding an ordinary scalar or rejecting an invalid reflection value. -/
def encoderEncodeValue (value : Option EntryScalar) (prior sinkError depth : Nat) :
    WriteMessageResult × Nat :=
  match value with
  | none => (⟨[],[],prior⟩,depth)
  | some scalar => (encoderWriteMessage (scalarMessage scalar) 0 sinkError,1)

def encoderEncode (value : Option EntryScalar) (prior sinkError depth : Nat) :
    WriteMessageResult × Nat :=
  encoderEncodeValue value prior sinkError depth

theorem encoderWriteMessage_resets (body : List Nat) (prior err : Nat) :
    (encoderWriteMessage body prior err).nextBuffer = List.replicate 9 0 := rfl
theorem encoderEncode_zero :
    (encoderEncode (some (.signed 0)) 2 0 2).1.attempted = [3,4,0,0] := rfl
theorem encoderEncodeValue_clearsError :
    (encoderEncodeValue (some (.boolean true)) 2 0 2).1.firstError = 0 := rfl

end GoLean.Encoding.Gob
