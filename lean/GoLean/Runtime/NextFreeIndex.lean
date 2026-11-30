import GoLean.Math.Bits.TrailingZeros
import GoLean.Runtime.GCBitAddress

namespace GoLean.Runtime.NextFreeIndex

inductive Result where
  | returned (value freeIndex : UInt16) (cache : UInt64)
  | fatal
  | exhausted
  deriving DecidableEq, Repr

private def fromCache (bytes : Nat → UInt8) (limit : UInt16) :
    Nat → UInt16 → UInt64 → Result
  | 0, _, _ => .exhausted
  | fuel + 1, index, cache =>
    let bit := GoLean.Math.Bits.trailingZeros64 cache.toBitVec
    if bit = 64 then
      let next := (index + 64) &&& ~~~63
      if next ≥ limit then .returned limit limit cache
      else fromCache bytes limit fuel next (GCBitAddress.refillAllocCache bytes (next / 8))
    else
      let result := index + bit.toUInt16
      if result ≥ limit then .returned limit limit cache
      else
        let next := result + 1
        let remaining := (cache.toNat >>> (bit + 1)).toUInt64
        let updated :=
          if next % 64 = 0 && next != limit
          then GCBitAddress.refillAllocCache bytes (next / 8)
          else remaining
        .returned result next updated

-- Go 1.27.0, runtime/mbitmap.go:1115–1163. A span has at most
-- 1024 objects (internal/runtime/gc/sizeclasses.go:92).
def nextFreeIndex (bytes : Nat → UInt8) (first limit : UInt16) (cache : UInt64) : Result :=
  if first = limit then .returned first first cache
  else if first > limit then .fatal
  else fromCache bytes limit 17 first cache

theorem nextFreeIndex_atEnd (bytes : Nat → UInt8) (limit : UInt16) (cache : UInt64) :
    nextFreeIndex bytes limit limit cache = .returned limit limit cache := by
  simp [nextFreeIndex]

theorem nextFreeIndex_invalid (bytes : Nat → UInt8) (first limit : UInt16) (cache : UInt64)
    (h : limit < first) : nextFreeIndex bytes first limit cache = .fatal := by
  have different : first ≠ limit := by
    intro eq
    subst first
    exact UInt16.lt_irrefl _ h
  simp [nextFreeIndex, different, h]

theorem nextFreeIndex_lastBit :
    nextFreeIndex (fun _ => 0) 0 64 0x8000000000000000 = .returned 63 64 0 := rfl

end GoLean.Runtime.NextFreeIndex
