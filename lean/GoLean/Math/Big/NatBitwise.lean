import GoLean.Math.Big.NatStorage

namespace GoLean.Math.Big.NatBitwise

private def store (z : NatStorage width) (words : List (BitVec width)) : NatStorageResult width :=
  let written := natSet z words
  { written with slice := (natNorm written.slice).slice }

-- Go 1.27.0 math/big/nat.go:552–563 and 582–635.
def bitAnd (z : NatStorage width) (x y : List (BitVec width)) : NatStorageResult width :=
  store z (List.zipWith (· &&& ·) x y)

private def andNotWords : List (BitVec width) → List (BitVec width) → List (BitVec width)
  | x, [] => x
  | [], _ => []
  | x :: xs, y :: ys => (x &&& ~~~y) :: andNotWords xs ys

def andNot (z : NatStorage width) (x y : List (BitVec width)) : NatStorageResult width :=
  store z (andNotWords x y)

private def zipWithTail (f : BitVec width → BitVec width → BitVec width) :
    List (BitVec width) → List (BitVec width) → List (BitVec width)
  | x, [] => x
  | [], y => y
  | x :: xs, y :: ys => f x y :: zipWithTail f xs ys

def bitOr (z : NatStorage width) (x y : List (BitVec width)) : NatStorageResult width :=
  store z (zipWithTail (· ||| ·) x y)

def bitXor (z : NatStorage width) (x y : List (BitVec width)) : NatStorageResult width :=
  store z (zipWithTail (· ^^^ ·) x y)

theorem andDropsHighWord :
    bitAnd (⟨[7,9,11], 3, false⟩ : NatStorage 8) [15,16] [5] =
      ⟨⟨[5,9,11], 1, false⟩, true⟩ := rfl

theorem andNotKeepsHighWord :
    andNot (⟨[], 0, true⟩ : NatStorage 8) [3,8] [1] =
      ⟨⟨[2,8,0,0,0,0], 2, false⟩, false⟩ := rfl

theorem orCopiesLongerTail :
    bitOr (⟨[19,27,35], 1, false⟩ : NatStorage 8) [1] [4,8] =
      ⟨⟨[5,8,35], 2, false⟩, true⟩ := rfl

theorem xorCancelsAndNormalizes :
    bitXor (⟨[1,2,3], 2, false⟩ : NatStorage 8) [1,2] [1,2] =
      ⟨⟨[0,0,3], 0, false⟩, true⟩ := rfl

end GoLean.Math.Big.NatBitwise
