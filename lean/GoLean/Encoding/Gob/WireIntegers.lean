import GoLean.Encoding.Gob.DecBuffer

namespace GoLean.Encoding.Gob

inductive WireRead (α : Type)
  | ok (value : α) (next : DecBuffer)
  | error (status : String) (next : DecBuffer)

def decoderStateDecodeUint (b : DecBuffer) : WireRead Nat :=
  let (firstByte, eof, next) := decBufferReadByte b
  if eof then .error "eof" next
  else if firstByte ≤ 127 then .ok firstByte next
  else
    let count := 256-firstByte
    if count > 8 then .error "width" next
    else if count > decBufferLen next then .error "short" next
    else
      let (octets, _, tail) := decBufferRead next count
      .ok (octets.foldl (fun u octet => (u <<< 8) ||| octet) 0) tail

def decoderStateDecodeInt (b : DecBuffer) : WireRead Int :=
  match decoderStateDecodeUint b with
  | .error status next => .error status next
  | .ok value next => .ok (if value % 2 == 0 then Int.ofNat (value/2) else -Int.ofNat (value/2)-1) next

def decoderStateGetLength (width : Nat) (b : DecBuffer) : WireRead (Nat × Bool) :=
  match decoderStateDecodeUint b with
  | .error status next => .error status next
  | .ok value next =>
    let limit := if width == 64 then 2^33 else 2^30
    if value ≥ 2^(width-1) || value ≥ limit || value > decBufferLen next then .ok (0,false) next
    else .ok (value,true) next

def ignoreUint (b : DecBuffer) : WireRead Unit :=
  match decoderStateDecodeUint b with
  | .error status next => .error status next
  | .ok _ next => .ok () next

def ignoreTwoUints (b : DecBuffer) : WireRead Unit :=
  match ignoreUint b with
  | .error status next => .error status next
  | .ok _ next => ignoreUint next

theorem decoderStateDecodeUint_short :
    decoderStateDecodeUint ⟨[254,1],0,2⟩ = .error "short" ⟨[254,1],1,2⟩ := rfl
theorem decoderStateDecodeInt_negative :
    decoderStateDecodeInt ⟨[3],0,1⟩ = .ok (-2) ⟨[3],1,1⟩ := rfl
theorem decoderStateGetLength_insufficient :
    decoderStateGetLength 64 ⟨[2,0],0,2⟩ = .ok (0,false) ⟨[2,0],1,2⟩ := rfl
theorem ignoreUint_consumes :
    ignoreUint ⟨[2,3],0,2⟩ = .ok () ⟨[2,3],1,2⟩ := rfl
theorem ignoreTwoUints_secondEof :
    ignoreTwoUints ⟨[1],0,1⟩ = .error "eof" ⟨[1],1,1⟩ := rfl

end GoLean.Encoding.Gob
