namespace GoLean.Encoding.Json

structure BufferedDecoderState where
  buffer : Option (List Nat)
  reader : Nat
  offset : Int

/-- A successful result describes the state inserted by pointer into the pool.
https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/pools.go#L137-L140 -/
def putBufferedDecoder (state : Option BufferedDecoderState) : Except Unit BufferedDecoderState :=
  match state with
  | none => .error ()
  | some s => .ok { s with buffer := none }

theorem putBufferedDecoder_detachesBuffer (s : BufferedDecoderState) :
    putBufferedDecoder (some s) = .ok ⟨none, s.reader, s.offset⟩ := rfl

/-- https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/export.go#L77-L79 -/
def exportPutBufferedDecoder (state : Option BufferedDecoderState) : Except Unit BufferedDecoderState :=
  putBufferedDecoder state

theorem exportPutBufferedDecoder_forwards (state : Option BufferedDecoderState) :
    exportPutBufferedDecoder state = putBufferedDecoder state := rfl

end GoLean.Encoding.Json
