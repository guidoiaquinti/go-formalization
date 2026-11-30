import GoLean.Index.Suffixarray.Sais

namespace GoLean.Index.Suffixarray

inductive RecurseStorage where
  | old | middle | fresh

structure RecurseView (width : Nat) where
  sorted : List (BitVec width)
  packed : List (BitVec width)
  storage : RecurseStorage
  oldHead : Option (BitVec width)
  middleHead : Option (BitVec width)

private def recurse (sort : List Nat → Int → SaisResult width)
    (sa old : List (BitVec width)) (n : Nat) : RecurseView width :=
  let midLen := sa.length - 2*n
  let middle := (sa.drop n).take midLen
  let text := sa.drop (n+midLen)
  let useMiddle := old.length < midLen
  let input := if useMiddle then middle else old
  let fresh := input.length < n
  let head := if fresh then 0 else (input.headD 0).toInt
  let result := sort (text.map BitVec.toNat) head
  let marker := some (BitVec.ofInt width result.scratchHead)
  ⟨result.order,text,if fresh then .fresh else if useMiddle then .middle else .old,
    if fresh || useMiddle then old.head? else marker,
    if !fresh && useMiddle then marker else middle.head?⟩

def recurse32 := recurse sais32
def recurse64 := recurse sais64

theorem recurse32_tail (sa old : List (BitVec 32)) (n : Nat) :
    (recurse32 sa old n).packed = sa.drop (n + (sa.length - 2*n)) := rfl

theorem recurse64_tail (sa old : List (BitVec 64)) (n : Nat) :
    (recurse64 sa old n).packed = sa.drop (n + (sa.length - 2*n)) := rfl

end GoLean.Index.Suffixarray
