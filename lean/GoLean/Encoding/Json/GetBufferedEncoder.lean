import GoLean.Encoding.Json.EncoderInit

namespace GoLean.Encoding.Json

/-- Reuses the pool-selected buffer or sizes a new buffer from the previous length.
https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/pools.go#L44-L55 -/
def getBufferedEncoder (capacity : Option Nat) (previous : Nat) (multiline : Bool)
    (colon : Option Bool) : FreshEncoder :=
  let capacity := capacity.getD (2 ^ ((previous ||| 63).log2 + 1))
  resetEncoderState 0 capacity none multiline colon none none

theorem getBufferedEncoder_retains (capacity previous : Nat) (multiline : Bool)
    (colon : Option Bool) :
    (getBufferedEncoder (some capacity) previous multiline colon).capacity = capacity := rfl

theorem getBufferedEncoder_crossesPowerOfTwo :
    (getBufferedEncoder none 63 false none).capacity = 64 ∧
    (getBufferedEncoder none 64 false none).capacity = 128 := ⟨rfl, rfl⟩

/-- https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/export.go#L60-L62 -/
def exportGetBufferedEncoder (capacity : Option Nat) (previous : Nat) (multiline : Bool)
    (colon : Option Bool) : FreshEncoder :=
  getBufferedEncoder capacity previous multiline colon

theorem exportGetBufferedEncoder_forwards (capacity : Option Nat) (previous : Nat)
    (multiline : Bool) (colon : Option Bool) :
    exportGetBufferedEncoder capacity previous multiline colon =
      getBufferedEncoder capacity previous multiline colon := rfl

end GoLean.Encoding.Json
