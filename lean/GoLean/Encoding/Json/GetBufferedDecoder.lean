import GoLean.Encoding.Json.DecoderInit

namespace GoLean.Encoding.Json

/-- Reinitializes the selected decoder with a nil reader and the caller's bytes.
https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/pools.go#L121-L136 -/
def getBufferedDecoder (pooled : Option Nat) (fresh : Nat) (buffer : List Nat)
    (updates : List (Bool × Bool)) : Nat × FreshDecoder :=
  (pooled.getD fresh, resetDecoderState 0 buffer updates)

theorem getBufferedDecoder_reuses (id fresh : Nat) (buffer : List Nat)
    (updates : List (Bool × Bool)) :
    (getBufferedDecoder (some id) fresh buffer updates).1 = id := rfl

theorem getBufferedDecoder_startsAtBuffer (pooled : Option Nat) (fresh : Nat)
    (buffer : List Nat) (updates : List (Bool × Bool)) :
    let d := (getBufferedDecoder pooled fresh buffer updates).2
    d.reader = 0 ∧ d.unread = buffer ∧ d.offset = 0 ∧ d.depth = 1 :=
  resetDecoderState_startsAtBuffer 0 buffer updates

/-- https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/export.go#L74-L76 -/
def exportGetBufferedDecoder (pooled : Option Nat) (fresh : Nat) (buffer : List Nat)
    (updates : List (Bool × Bool)) : Nat × FreshDecoder :=
  getBufferedDecoder pooled fresh buffer updates

theorem exportGetBufferedDecoder_forwards (pooled : Option Nat) (fresh : Nat)
    (buffer : List Nat) (updates : List (Bool × Bool)) :
    exportGetBufferedDecoder pooled fresh buffer updates =
      getBufferedDecoder pooled fresh buffer updates := rfl

end GoLean.Encoding.Json
