import GoLean.Math.Big.NatMul
import GoLean.Math.Big.IntWords

namespace GoLean.Math.Big.IntMulLow

open NatMul (natMul natSqr)

-- Go 1.27.0 math/big/int.go:191–204. Identity controls the square path;
-- distinct operands determine the sign only when the magnitude is nonzero.
def multiply (destination : NatStorage width) (x y : IntWords width)
    (sameInputs aliasDestination : Bool) : Bool × NatStorageResult width :=
  if sameInputs then (false, natSqr destination x.words aliasDestination)
  else
    let result := natMul destination x.words y.words aliasDestination
    (result.slice.length > 0 && x.negative != y.negative, result)

-- math/big/int.go:491–510.
def low32 (x : List (BitVec width)) : BitVec 32 :=
  BitVec.ofNat 32 (x.headD 0).toNat

-- Reuse the checked low-word projection already underlying Int.Uint64,
-- without changing the IntWords evidence.
def low64 (x : List (BitVec width)) : Nat :=
  (intToUint64 (some ⟨false, x⟩)).getD 0

theorem multiplySameSignClear (z : NatStorage width) (x y : IntWords width) (a : Bool) :
    (multiply z x y true a).1 = false := rfl

theorem low32TwoWords (x y : BitVec 64) :
    low32 [x,y] = BitVec.ofNat 32 x.toNat := rfl

theorem low64TwoLimbs : low64 ([0x89abcdef,0x01234567,0xffffffff] : List (BitVec 32)) =
    0x0123456789abcdef := rfl

end GoLean.Math.Big.IntMulLow
