import Init.Data.BitVec.Basic

namespace GoLean.Math.Big

structure NatStorage (width : Nat) where
  backing : List (BitVec width)
  length : Nat
  nilSlice : Bool

structure NatStorageResult (width : Nat) where
  slice : NatStorage width
  reused : Bool

def natMake (z : NatStorage width) (n : Int) : Option (NatStorageResult width) :=
  if n < 0 then none
  else if n.toNat ≤ z.backing.length then some ⟨{ z with length := n.toNat }, true⟩
  else
    let cap := if n = 1 then 1 else n.toNat + 4
    some ⟨⟨List.replicate cap 0, n.toNat, false⟩, false⟩

def natSet (z : NatStorage width) (x : List (BitVec width)) : NatStorageResult width :=
  match natMake z x.length with
  | none => ⟨z, true⟩
  | some r => { r with slice.backing := x ++ r.slice.backing.drop x.length }

def natSetWord (z : NatStorage width) (x : BitVec width) : NatStorageResult width :=
  natSet z (if x = 0 then [] else [x])

def natSetUint64 (z : NatStorage width) (x : BitVec 64) : NatStorageResult width :=
  if width = 32 && x.toNat ≥ 2^32 then
    natSet z [BitVec.ofNat width x.toNat, BitVec.ofNat width (x.toNat / 2^32)]
  else natSetWord z (BitVec.ofNat width x.toNat)

def natNorm (z : NatStorage width) : NatStorageResult width :=
  let trimmed := ((z.backing.take z.length).reverse.dropWhile (· == 0)).length
  ⟨{ z with length := trimmed }, true⟩

private def compareHigh : List (BitVec width) → List (BitVec width) → Int
  | a :: as, b :: bs =>
    if a.toNat < b.toNat then -1 else if a.toNat > b.toNat then 1 else compareHigh as bs
  | _, _ => 0

def natCmp (x y : List (BitVec width)) : Int :=
  if x.length < y.length then -1 else if x.length > y.length then 1
  else compareHigh x.reverse y.reverse

theorem natMake_negative (z : NatStorage width) : natMake z (-1) = none := rfl
theorem natSet_empty :
    natSet (⟨[37], 1, false⟩ : NatStorage 64) [] = ⟨⟨[37], 0, false⟩, true⟩ := rfl
theorem natSetWord_zero :
    natSetWord (⟨[89], 1, false⟩ : NatStorage 64) 0 = ⟨⟨[89], 0, false⟩, true⟩ := rfl
theorem natSetUint64_split :
    natSetUint64 (⟨[], 0, true⟩ : NatStorage 32) 0x123456789abcdef0 =
      ⟨⟨[0x9abcdef0, 0x12345678, 0, 0, 0, 0], 2, false⟩, false⟩ := rfl
theorem natNorm_trailing :
    natNorm (⟨[5, 0, 0, 8], 3, false⟩ : NatStorage 64) = ⟨⟨[5, 0, 0, 8], 1, false⟩, true⟩ := rfl
theorem natCmp_length :
    natCmp ([0, 0] : List (BitVec 64)) [7] = 1 := rfl

end GoLean.Math.Big
