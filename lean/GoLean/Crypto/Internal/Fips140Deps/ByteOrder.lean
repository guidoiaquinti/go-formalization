import GoLean.Encoding.Binary.EndianRead
import GoLean.Encoding.Binary.EndianAppend

namespace GoLean.Crypto.Internal.Fips140Deps.ByteOrder

open GoLean.Encoding.Binary

/- Go 1.27.0 crypto/internal/fips140deps/byteorder/byteorder.go:9–55 delegates
to internal/byteorder/byteorder.go:9–145. The shared models project slice
bounds checks, byte updates, appends and the observable backing-store alias. -/

def leUint16 := littleUint16
def beUint32 := bigUint32
def beUint64 := bigUint64
def leUint64 := littleUint64

def bePutUint16 := bigPutUint16
def bePutUint32 := bigPutUint32
def bePutUint64 := bigPutUint64
def lePutUint16 := littlePutUint16
def lePutUint64 := littlePutUint64

def beAppendUint16 := bigAppendUint16
def beAppendUint32 := bigAppendUint32
def beAppendUint64 := bigAppendUint64

theorem leUint16_prefix (input : List (BitVec 8)) :
    leUint16 input = leUint16 (input.take 2) := littleUint16_prefix input

theorem beUint32_prefix (input : List (BitVec 8)) :
    beUint32 input = beUint32 (input.take 4) := bigUint32_prefix input

theorem beUint64_prefix (input : List (BitVec 8)) :
    beUint64 input = beUint64 (input.take 8) := bigUint64_prefix input

theorem leUint64_prefix (input : List (BitVec 8)) :
    leUint64 input = leUint64 (input.take 8) := littleUint64_prefix input

theorem bePutUint16_short (word : BitVec 16) (input : List (BitVec 8))
    (short : input.length < 2) : bePutUint16 word input = (false, input) :=
  bigPutUint16_short word input short

theorem bePutUint32_short (word : BitVec 32) (input : List (BitVec 8))
    (short : input.length < 4) : bePutUint32 word input = (false, input) :=
  bigPutUint32_short word input short

theorem bePutUint64_short (word : BitVec 64) (input : List (BitVec 8))
    (short : input.length < 8) : bePutUint64 word input = (false, input) :=
  bigPutUint64_short word input short

theorem lePutUint16_short (word : BitVec 16) (input : List (BitVec 8))
    (short : input.length < 2) : lePutUint16 word input = (false, input) :=
  littlePutUint16_short word input short

theorem lePutUint64_short (word : BitVec 64) (input : List (BitVec 8))
    (short : input.length < 8) : lePutUint64 word input = (false, input) :=
  littlePutUint64_short word input short

theorem beAppendUint16_reused (word : BitVec 16) (length : Nat) (backing : List (BitVec 8)) :
    (beAppendUint16 word length backing).reused = decide (length + 2 ≤ backing.length) :=
  bigAppendUint16_reused word length backing

theorem beAppendUint32_reused (word : BitVec 32) (length : Nat) (backing : List (BitVec 8)) :
    (beAppendUint32 word length backing).reused = decide (length + 4 ≤ backing.length) :=
  bigAppendUint32_reused word length backing

theorem beAppendUint64_reused (word : BitVec 64) (length : Nat) (backing : List (BitVec 8)) :
    (beAppendUint64 word length backing).reused = decide (length + 8 ≤ backing.length) :=
  bigAppendUint64_reused word length backing

end GoLean.Crypto.Internal.Fips140Deps.ByteOrder
