import Init.Data.BitVec.Basic

namespace GoLean.Compiler.SyntaxExprFlags

def readIsVoid (word : BitVec 16) : Bool :=
  word.toNat.testBit 0

def setIsVoid (word : BitVec 16) : BitVec 16 :=
  word ||| 1

theorem readIsVoid_bit (word : BitVec 16) :
    readIsVoid word = word.toNat.testBit 0 := rfl

theorem setIsVoid_bit (word : BitVec 16) :
    setIsVoid word = word ||| 1 := rfl

def readIsType (word : BitVec 16) : Bool :=
  word.toNat.testBit 1

def setIsType (word : BitVec 16) : BitVec 16 :=
  word ||| 2

theorem readIsType_bit (word : BitVec 16) :
    readIsType word = word.toNat.testBit 1 := rfl

theorem setIsType_bit (word : BitVec 16) :
    setIsType word = word ||| 2 := rfl

def readIsBuiltin (word : BitVec 16) : Bool :=
  word.toNat.testBit 2

def setIsBuiltin (word : BitVec 16) : BitVec 16 :=
  word ||| 4

theorem readIsBuiltin_bit (word : BitVec 16) :
    readIsBuiltin word = word.toNat.testBit 2 := rfl

theorem setIsBuiltin_bit (word : BitVec 16) :
    setIsBuiltin word = word ||| 4 := rfl

def readIsValue (word : BitVec 16) : Bool :=
  word.toNat.testBit 3

def setIsValue (word : BitVec 16) : BitVec 16 :=
  word ||| 8

theorem readIsValue_bit (word : BitVec 16) :
    readIsValue word = word.toNat.testBit 3 := rfl

theorem setIsValue_bit (word : BitVec 16) :
    setIsValue word = word ||| 8 := rfl

def readIsNil (word : BitVec 16) : Bool :=
  word.toNat.testBit 4

def setIsNil (word : BitVec 16) : BitVec 16 :=
  word ||| 16

theorem readIsNil_bit (word : BitVec 16) :
    readIsNil word = word.toNat.testBit 4 := rfl

theorem setIsNil_bit (word : BitVec 16) :
    setIsNil word = word ||| 16 := rfl

def readAddressable (word : BitVec 16) : Bool :=
  word.toNat.testBit 5

def setAddressable (word : BitVec 16) : BitVec 16 :=
  word ||| 32

theorem readAddressable_bit (word : BitVec 16) :
    readAddressable word = word.toNat.testBit 5 := rfl

theorem setAddressable_bit (word : BitVec 16) :
    setAddressable word = word ||| 32 := rfl

def readAssignable (word : BitVec 16) : Bool :=
  word.toNat.testBit 6

def setAssignable (word : BitVec 16) : BitVec 16 :=
  word ||| 64

theorem readAssignable_bit (word : BitVec 16) :
    readAssignable word = word.toNat.testBit 6 := rfl

theorem setAssignable_bit (word : BitVec 16) :
    setAssignable word = word ||| 64 := rfl

def readHasOk (word : BitVec 16) : Bool :=
  word.toNat.testBit 7

def setHasOk (word : BitVec 16) : BitVec 16 :=
  word ||| 128

theorem readHasOk_bit (word : BitVec 16) :
    readHasOk word = word.toNat.testBit 7 := rfl

theorem setHasOk_bit (word : BitVec 16) :
    setHasOk word = word ||| 128 := rfl

def readIsRuntimeHelper (word : BitVec 16) : Bool :=
  word.toNat.testBit 8

def setIsRuntimeHelper (word : BitVec 16) : BitVec 16 :=
  word ||| 256

theorem readIsRuntimeHelper_bit (word : BitVec 16) :
    readIsRuntimeHelper word = word.toNat.testBit 8 := rfl

theorem setIsRuntimeHelper_bit (word : BitVec 16) :
    setIsRuntimeHelper word = word ||| 256 := rfl

end GoLean.Compiler.SyntaxExprFlags
