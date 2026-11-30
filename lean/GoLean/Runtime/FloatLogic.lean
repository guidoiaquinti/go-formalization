import Init.Data.BitVec.Lemmas

namespace GoLean.Runtime.FloatLogic

/-- Storage width selected by unsafe.Sizeof in runtime/minmax.go. -/
inductive Width where
  | binary32
  | binary64

def Width.bits : Width → Nat
  | .binary32 => 32
  | .binary64 => 64

/-- Bitwise OR of two values of the same floating type, using integer storage. -/
def forbits (width : Width) (x y : BitVec width.bits) : BitVec width.bits :=
  match width with
  | .binary32 => x ||| y
  | .binary64 => x ||| y

/-- Bitwise AND of two values of the same floating type, using integer storage. -/
def fandbits (width : Width) (x y : BitVec width.bits) : BitVec width.bits :=
  match width with
  | .binary32 => x &&& y
  | .binary64 => x &&& y

theorem forbits_bit (width : Width) (x y : BitVec width.bits) (i : Nat) :
    (forbits width x y).getLsbD i = (x.getLsbD i || y.getLsbD i) := by
  cases width <;> exact BitVec.getLsbD_or

theorem fandbits_bit (width : Width) (x y : BitVec width.bits) (i : Nat) :
    (fandbits width x y).getLsbD i = (x.getLsbD i && y.getLsbD i) := by
  cases width <;> exact BitVec.getLsbD_and

end GoLean.Runtime.FloatLogic
