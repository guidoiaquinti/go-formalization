import GoLean.Encoding.Gob.EncodeBuffer

namespace GoLean.Encoding.Gob

structure TypeSendResult where
  attempted : List Nat
  restored : Bool
  failed : Bool

/-- Bounded descriptor graph with an optional first-message sink rejection. -/
def encoderSendActualType (id : Nat) (children : List Nat) (known reject : Bool) :
    TypeSendResult :=
  if known then ⟨[],true,false⟩
  else if reject then ⟨[id],false,true⟩
  else ⟨id :: children,true,false⟩

def encoderSendType (id : Nat) (children : List Nat) (described known reject : Bool) :
    TypeSendResult :=
  if described then encoderSendActualType id children known reject else ⟨[],known,false⟩

def encoderSendTypeDescriptor (id : Nat) (children : List Nat) (described known reject : Bool) :
    TypeSendResult :=
  if described then encoderSendType id children true known reject else ⟨[],true,false⟩

def encoderSendTypeId (id : Nat) (known : Bool) (out : EncBuffer) : EncBuffer :=
  encoderStateEncodeInt out (if known then Int.ofNat id else 0)

theorem encoderSendActualType_retry :
    encoderSendActualType 64 [65] false true = ⟨[64],false,true⟩ := rfl
theorem encoderSendType_basic : encoderSendType 2 [] false false true = ⟨[],false,false⟩ := rfl
theorem encoderSendTypeDescriptor_basic :
    encoderSendTypeDescriptor 2 [] false false true = ⟨[],true,false⟩ := rfl
theorem encoderSendTypeId_missing : encoderSendTypeId 64 false [9] = [9,0] := rfl

end GoLean.Encoding.Gob
