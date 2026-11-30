import Init.Data.BitVec.Basic

namespace GoLean.Internal.Strconv

/-- Raw IEEE binary floating carriers, without arithmetic or NaN normalization. -/
structure RawFloat (width : Nat) where
  word : BitVec width
  deriving DecidableEq

/-- Go 1.27.0 src/internal/strconv/deps.go:13–16. -/
def float64frombits (word : BitVec 64) : RawFloat 64 := ⟨word⟩
def float32frombits (word : BitVec 32) : RawFloat 32 := ⟨word⟩
def float64bits (value : RawFloat 64) : BitVec 64 := value.word
def float32bits (value : RawFloat 32) : BitVec 32 := value.word

/-- Go's self-inequality is true exactly for an all-ones exponent and a nonzero fraction. -/
def isNaN (value : RawFloat 64) : Bool :=
  value.word &&& 0x7ff0000000000000 == 0x7ff0000000000000 &&
    value.word &&& 0x000fffffffffffff != 0

def inf (sign : Int) : RawFloat 64 :=
  float64frombits (if sign < 0 then 0xfff0000000000000 else 0x7ff0000000000000)

def nan : RawFloat 64 := float64frombits 0x7ff8000000000001

theorem float64frombits_roundTrip (word : BitVec 64) :
    (float64frombits word).word = word := rfl

theorem float32frombits_roundTrip (word : BitVec 32) :
    (float32frombits word).word = word := rfl

theorem float64bits_roundTrip (value : RawFloat 64) :
    float64frombits (float64bits value) = value := rfl

theorem float32bits_roundTrip (value : RawFloat 32) :
    float32frombits (float32bits value) = value := rfl

theorem isNaN_distinguishesInfinity :
    isNaN ⟨0x7ff0000000000000⟩ = false ∧
    isNaN ⟨0xfff0000000000001⟩ = true := by decide

theorem inf_sign (sign : Int) :
    (inf sign).word = (if sign < 0 then 0xfff0000000000000 else 0x7ff0000000000000) := rfl

theorem nan_word : nan.word = 0x7ff8000000000001 := rfl

end GoLean.Internal.Strconv
