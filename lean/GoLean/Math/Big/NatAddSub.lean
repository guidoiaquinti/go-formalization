import GoLean.Math.Big.NatStorage
import GoLean.Math.Big.VectorArith

namespace GoLean.Math.Big.NatAddSub

def words (width n value : Nat) : List (BitVec width) :=
  (List.range n).map fun i => BitVec.ofNat width (value / 2^(width*i))

def magnitude (items : List (BitVec w)) : Nat :=
  items.foldr (fun word rest => word.toNat + 2^w * rest) 0

private def write (z : NatStorage w) (n value : Nat) : NatStorageResult w :=
  natSet z (words w n value)

private def normalized (r : NatStorageResult w) : NatStorageResult w :=
  {r with slice := (natNorm r.slice).slice}

/-- Go 1.27.0 math/big/nat.go:97–120. A nonempty shorter operand
    triggers an extra carry word before normalization. -/
def natAdd (z : NatStorage w) (x y : List (BitVec w)) : NatStorageResult w :=
  if x.isEmpty then natSet z y
  else if y.isEmpty then natSet z x
  else
    let n := max x.length y.length
    let (low,high) := VectorArith.addVV w n (magnitude x) (magnitude y)
    normalized (write z (n+1) (low + high * 2^(w*n)))

structure SubResult (w : Nat) where
  failed : Bool
  result : NatStorageResult w

/-- Go 1.27.0 math/big/nat.go:123–149. A short left operand fails
    before writes. A final borrow fails after the low words are stored. -/
def natSub (z : NatStorage w) (x y : List (BitVec w)) : SubResult w :=
  if x.length < y.length then ⟨true, ⟨z,true⟩⟩
  else if y.isEmpty then ⟨false, natSet z x⟩
  else
    let (low,borrow) := VectorArith.subVV w x.length (magnitude x) (magnitude y)
    let updated := write z x.length low
    if borrow != 0 then ⟨true,updated⟩ else ⟨false, normalized updated⟩

/-- Go 1.27.0 math/big/nat.go:230–241. Adds in place, drops overflow
    beyond the original window, and leaves its length unchanged. -/
def addTo (z : NatStorage w) (x : List (BitVec w)) : NatStorageResult w :=
  if x.isEmpty then ⟨z,true⟩
  else
    let (low, _) := VectorArith.addVV w z.length (magnitude (z.backing.take z.length)) (magnitude x)
    write z z.length low

theorem natAdd_empty (z : NatStorage w) (x : List (BitVec w)) :
    natAdd z x [] = natSet z x := by cases x <;> rfl

theorem natSub_short (z : NatStorage w) (x y : List (BitVec w)) (h : x.length < y.length) :
    natSub z x y = ⟨true,⟨z,true⟩⟩ := by simp [natSub,h]

theorem addTo_empty (z : NatStorage w) : addTo z [] = ⟨z,true⟩ := rfl

end GoLean.Math.Big.NatAddSub
