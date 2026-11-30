import GoLean.Runtime.AlignDown
import GoLean.Strconv.IntegerBits

namespace GoLean.Runtime

/-- The addition and subtraction in the source both use native uintptr width. -/
def alignUp (n a : BitVec width) : BitVec width :=
  alignDown (n + a - 1) a

def isPowerOfTwo (a : BitVec width) : Bool :=
  GoLean.Strconv.isPowerOfTwo a

theorem alignUp_bit (n a : BitVec width) (i : Nat) (inRange : i < width) :
    (alignUp n a).getLsbD i = ((n + a - 1).getLsbD i && !(a - 1).getLsbD i) :=
  alignDown_bit (n + a - 1) a i inRange

theorem alignUp_wrap32 : alignUp (0xffffffff : BitVec 32) 2 = 0 := by decide

theorem isPowerOfTwo_zero (width : Nat) :
    isPowerOfTwo (0 : BitVec width) = true :=
  GoLean.Strconv.powerOfTwo_zero width

theorem isPowerOfTwo_allOnes64 :
    isPowerOfTwo (0xffffffffffffffff : BitVec 64) = false := by decide

end GoLean.Runtime
