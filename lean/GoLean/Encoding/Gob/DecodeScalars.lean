import GoLean.Encoding.Gob.DecodeHelpers

namespace GoLean.Encoding.Gob

structure ScalarResult where
  value : Int
  overflowed : Bool
  remaining : Nat

private def signedValue (payload : List Nat) : Option (Int × Nat) :=
  decoderDecodeSingle (0 :: payload)

private def unsignedValue (payload : List Nat) : Option (Int × Nat) :=
  (signedValue payload).map fun (v,left) =>
    (if v < 0 then -2*v-1 else 2*v,left)

private def signedBounded (payload : List Nat) (prior bound : Int) : Option ScalarResult := do
  let (value, left) ← signedValue payload
  let overflowed := value < -bound || value ≥ bound
  return ⟨if overflowed then prior else value, overflowed, left⟩

private def unsignedBounded (payload : List Nat) (prior bound : Int) : Option ScalarResult := do
  let (value, left) ← unsignedValue payload
  let overflowed := value ≥ bound
  return ⟨if overflowed then prior else value, overflowed, left⟩

def decBool (payload : List Nat) : Option ScalarResult :=
  (unsignedValue payload).map fun (v,left) => ⟨if v == 0 then 0 else 1,false,left⟩

def decInt8 (payload : List Nat) (prior : Int) : Option ScalarResult :=
  signedBounded payload prior (2^7)
def decInt16 (payload : List Nat) (prior : Int) : Option ScalarResult :=
  signedBounded payload prior (2^15)
def decInt32 (payload : List Nat) (prior : Int) : Option ScalarResult :=
  signedBounded payload prior (2^31)
def decInt64 (payload : List Nat) : Option ScalarResult :=
  (signedValue payload).map fun (v,left) => ⟨v,false,left⟩

def decUint8 (payload : List Nat) (prior : Int) : Option ScalarResult :=
  unsignedBounded payload prior (2^8)
def decUint16 (payload : List Nat) (prior : Int) : Option ScalarResult :=
  unsignedBounded payload prior (2^16)
def decUint32 (payload : List Nat) (prior : Int) : Option ScalarResult :=
  unsignedBounded payload prior (2^32)
def decUint64 (payload : List Nat) : Option ScalarResult :=
  (unsignedValue payload).map fun (v,left) => ⟨v,false,left⟩

theorem decBool_example : decBool [1] = some ⟨1,false,0⟩ := rfl
theorem decInt8_example : decInt8 [254,1,0] 17 = some ⟨17,true,0⟩ := rfl
theorem decInt16_example : decInt16 [1] 17 = some ⟨-1,false,0⟩ := rfl
theorem decInt32_example : decInt32 [1] 17 = some ⟨-1,false,0⟩ := rfl
theorem decInt64_example : decInt64 [1] = some ⟨-1,false,0⟩ := rfl
theorem decUint8_example : decUint8 [254,1,0] 17 = some ⟨17,true,0⟩ := rfl
theorem decUint16_example : decUint16 [1] 17 = some ⟨1,false,0⟩ := rfl
theorem decUint32_example : decUint32 [1] 17 = some ⟨1,false,0⟩ := rfl
theorem decUint64_example : decUint64 [1] = some ⟨1,false,0⟩ := rfl

end GoLean.Encoding.Gob
