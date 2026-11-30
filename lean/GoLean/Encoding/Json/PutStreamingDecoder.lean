namespace GoLean.Encoding.Json

structure StreamingDecoderReturn where
  bytesBufferPool : Bool
  bufferCapacity : Option Nat
  readerPresent : Bool

/-- Models both return pools and the retained buffer header.
https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/pools.go#L153-L164 -/
def putStreamingDecoder (decoder : Option (Bool × Option Nat)) :
    Except Unit StreamingDecoderReturn :=
  match decoder with
  | none => .error ()
  | some (true, _) => .ok ⟨true, none, false⟩
  | some (false, capacity) =>
    .ok ⟨false, capacity.filter fun n => n ≤ 65536, false⟩

theorem putStreamingDecoder_detachesBorrowed (capacity : Option Nat) :
    putStreamingDecoder (some (true, capacity)) = .ok ⟨true, none, false⟩ := rfl

theorem putStreamingDecoder_retainsAtCutoff :
    putStreamingDecoder (some (false, some 65536)) = .ok ⟨false, some 65536, false⟩ := rfl

/-- https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/export.go#L84-L86 -/
def exportPutStreamingDecoder (decoder : Option (Bool × Option Nat)) :
    Except Unit StreamingDecoderReturn :=
  putStreamingDecoder decoder

theorem exportPutStreamingDecoder_forwards (decoder : Option (Bool × Option Nat)) :
    exportPutStreamingDecoder decoder = putStreamingDecoder decoder := rfl

end GoLean.Encoding.Json
