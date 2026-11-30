import GoLean.Encoding.Json.DecoderInit

namespace GoLean.Encoding.Json

structure StreamingDecoderPoolEntry where
  identity : Nat
  capacity : Option Nat

/-- Models pool selection and reset before any reads through the new reader.
https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/pools.go#L142-L152 -/
def getStreamingDecoder (reader : Nat) (isBytesBuffer : Bool)
    (borrowed streaming : StreamingDecoderPoolEntry) (updates : List (Bool × Bool)) :
    Nat × Option Nat × FreshDecoder :=
  let selected := if isBytesBuffer then borrowed else streaming
  (selected.identity, if isBytesBuffer then none else selected.capacity,
    resetDecoderState reader [] updates)

theorem getStreamingDecoder_borrowed (reader : Nat)
    (borrowed streaming : StreamingDecoderPoolEntry) (updates : List (Bool × Bool)) :
    getStreamingDecoder reader true borrowed streaming updates =
      (borrowed.identity, none, resetDecoderState reader [] updates) := rfl

theorem getStreamingDecoder_retainsStorage (reader : Nat)
    (borrowed streaming : StreamingDecoderPoolEntry) (updates : List (Bool × Bool)) :
    getStreamingDecoder reader false borrowed streaming updates =
      (streaming.identity, streaming.capacity, resetDecoderState reader [] updates) := rfl

/-- https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/export.go#L81-L83 -/
def exportGetStreamingDecoder (reader : Nat) (isBytesBuffer : Bool)
    (borrowed streaming : StreamingDecoderPoolEntry) (updates : List (Bool × Bool)) :
    Nat × Option Nat × FreshDecoder :=
  getStreamingDecoder reader isBytesBuffer borrowed streaming updates

theorem exportGetStreamingDecoder_forwards (reader : Nat) (isBytesBuffer : Bool)
    (borrowed streaming : StreamingDecoderPoolEntry) (updates : List (Bool × Bool)) :
    exportGetStreamingDecoder reader isBytesBuffer borrowed streaming updates =
      getStreamingDecoder reader isBytesBuffer borrowed streaming updates := rfl

end GoLean.Encoding.Json
