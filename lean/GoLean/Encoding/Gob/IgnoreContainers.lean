import GoLean.Encoding.Gob.WireIntegers

namespace GoLean.Encoding.Gob

def decoderIgnoreArrayHelper : Nat → DecBuffer → WireRead Unit
  | 0, b => .ok () b
  | n+1, b =>
    if decBufferLen b == 0 then .error "short-container" b
    else match ignoreUint b with
      | .error status next => .error status next
      | .ok _ next => decoderIgnoreArrayHelper n next

def decoderIgnoreArray (b : DecBuffer) (len : Nat) : WireRead Unit :=
  match decoderStateDecodeUint b with
  | .error status next => .error status next
  | .ok count next =>
    if count == len then decoderIgnoreArrayHelper count next
    else .error "mismatch" next

private def ignorePairs : Nat → DecBuffer → WireRead Unit
  | 0, b => .ok () b
  | n+1, b =>
    match ignoreTwoUints b with
    | .error status next => .error status next
    | .ok _ next => ignorePairs n next

def decoderIgnoreMap (b : DecBuffer) : WireRead Unit :=
  match decoderStateDecodeUint b with
  | .error status next => .error status next
  | .ok count next => ignorePairs count next

def decoderIgnoreSlice (b : DecBuffer) : WireRead Unit :=
  match decoderStateDecodeUint b with
  | .error status next => .error status next
  | .ok count next => decoderIgnoreArrayHelper count next

def decoderIgnoreGobDecoder (b : DecBuffer) : WireRead Unit :=
  match decoderStateGetLength 64 b with
  | .error status next => .error status next
  | .ok (count, true) next =>
    match decBufferDrop next count with
    | .ok done => .ok () done
    | .error status => .error status next
  | .ok (_, false) next => .error "short-callback" next

theorem decoderIgnoreArrayHelper_empty :
    decoderIgnoreArrayHelper 1 ⟨[],0,0⟩ = .error "short-container" ⟨[],0,0⟩ := rfl
theorem decoderIgnoreArray_mismatch :
    decoderIgnoreArray ⟨[1,2],0,2⟩ 0 = .error "mismatch" ⟨[1,2],1,2⟩ := rfl
theorem decoderIgnoreMap_example :
    decoderIgnoreMap ⟨[1,2,3],0,3⟩ = .ok () ⟨[1,2,3],3,3⟩ := rfl
theorem decoderIgnoreSlice_example :
    decoderIgnoreSlice ⟨[1,2],0,2⟩ = .ok () ⟨[1,2],2,2⟩ := rfl
theorem decoderIgnoreGobDecoder_example :
    decoderIgnoreGobDecoder ⟨[1,2,3],0,3⟩ = .ok () ⟨[1,2,3],2,3⟩ := rfl

end GoLean.Encoding.Gob
