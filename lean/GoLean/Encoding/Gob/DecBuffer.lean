namespace GoLean.Encoding.Gob

structure DecBuffer where
  data : List Nat
  offset : Nat
  capacity : Nat

def decBufferLen (b : DecBuffer) : Nat := b.data.length - b.offset
def decBufferBytes (b : DecBuffer) : List Nat := b.data.drop b.offset

def decBufferRead (b : DecBuffer) (len : Nat) : List Nat × Bool × DecBuffer :=
  let copied := (decBufferBytes b).take len
  (copied, copied.isEmpty && len != 0, {b with offset := b.offset + copied.length})

def decBufferReadByte (b : DecBuffer) : Nat × Bool × DecBuffer :=
  match decBufferBytes b with
  | [] => (0,true,b)
  | v :: _ => (v,false,{b with offset := b.offset+1})

def decBufferDrop (b : DecBuffer) (len : Nat) : Except String DecBuffer :=
  if len > decBufferLen b then .error "drop" else .ok {b with offset := b.offset+len}

def decBufferSetBytes (_b : DecBuffer) (data : List Nat) (capacity : Nat) : DecBuffer :=
  ⟨data,0,capacity⟩

def decBufferReset (b : DecBuffer) : DecBuffer := ⟨[],0,b.capacity⟩

theorem decBufferLen_reset (b : DecBuffer) : decBufferLen (decBufferReset b) = 0 := rfl
theorem decBufferBytes_set (b : DecBuffer) (data : List Nat) (cap : Nat) :
    decBufferBytes (decBufferSetBytes b data cap) = data := rfl
theorem decBufferRead_eof : (decBufferRead ⟨[],0,0⟩ 1).2.1 = true := rfl
theorem decBufferReadByte_eof : (decBufferReadByte ⟨[],0,0⟩).2.1 = true := rfl
theorem decBufferDrop_large : decBufferDrop ⟨[1],0,1⟩ 2 = .error "drop" := rfl
theorem decBufferSetBytes_offset (b : DecBuffer) (data : List Nat) (cap : Nat) :
    (decBufferSetBytes b data cap).offset = 0 := rfl
theorem decBufferReset_capacity (b : DecBuffer) : (decBufferReset b).capacity = b.capacity := rfl

end GoLean.Encoding.Gob
