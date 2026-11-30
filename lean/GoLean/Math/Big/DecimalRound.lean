import Lean

namespace GoLean.Math.Big.DecimalRound

structure Decimal where
  backing : List Nat
  used : Nat
  exponent : Int

def digits (x : Decimal) : List Nat := x.backing.take x.used

-- Go 1.27.0 math/big/decimal.go:33–38.
def atDigit (x : Decimal) (i : Int) : Nat :=
  if i < 0 || i.toNat ≥ x.used then 48 else x.backing[i.toNat]?.getD 48

-- math/big/decimal.go:192–197.
def appendZeros (prefixBytes : List Nat) (count : Int) : List Nat :=
  prefixBytes ++ List.replicate count.toNat 48

-- math/big/decimal.go:160–189.
def render (x : Decimal) : List Nat :=
  let visible := digits x
  if visible.isEmpty then [48]
  else if x.exponent ≤ 0 then appendZeros [48, 46] (-x.exponent) ++ visible
  else
    let i := x.exponent.toNat
    if i < visible.length then visible.take i ++ [46] ++ visible.drop i
    else appendZeros visible (x.exponent - Int.ofNat visible.length)

-- math/big/decimal.go:261–271.
def trim (x : Decimal) : Decimal :=
  let used := ((digits x).reverse.dropWhile (· == 48)).length
  { x with used, exponent := if used == 0 then 0 else x.exponent }

private def canRound (x : Decimal) (n : Int) : Bool :=
  0 ≤ n && n.toNat < x.used

-- math/big/decimal.go:202–210. The pinned caller supplies a valid index.
def shouldRoundUp (x : Decimal) (n : Nat) : Bool :=
  let next := x.backing[n]?.getD 48
  if next == 53 && n + 1 == x.used then
    n > 0 && (x.backing[n-1]?.getD 48 - 48) % 2 != 0
  else next ≥ 53

-- math/big/decimal.go:226–249.
def roundUp (x : Decimal) (n : Int) : Decimal :=
  if canRound x n then
    let kept := (digits x).take n.toNat
    let used := (kept.reverse.dropWhile (· ≥ 57)).length
    if used == 0 then
      { backing := x.backing.set 0 49, used := 1, exponent := x.exponent + 1 }
    else
      let index := used - 1
      { x with backing := x.backing.set index (x.backing[index]?.getD 48 + 1), used }
  else x

-- math/big/decimal.go:251–259.
def roundDown (x : Decimal) (n : Int) : Decimal :=
  if canRound x n then trim { x with used := n.toNat } else x

-- math/big/decimal.go:214–224.
def round (x : Decimal) (n : Int) : Decimal :=
  if canRound x n then
    if shouldRoundUp x n.toNat then roundUp x n else roundDown x n
  else x

theorem aboveWindow (x : Decimal) (i : Int) (outside : (x.used : Int) ≤ i) :
    atDigit x i = 48 := by
  have h : x.used ≤ i.toNat := by omega
  simp [atDigit, h]

theorem appendNegative (bytes : List Nat) : appendZeros bytes (-1) = bytes := by
  simp [appendZeros]

theorem renderEmpty (backing : List Nat) (e : Int) :
    render ⟨backing, 0, e⟩ = [48] := rfl

theorem trimZero (tailBytes : List Nat) (e : Int) :
    trim ⟨48 :: tailBytes, 1, e⟩ = ⟨48 :: tailBytes, 0, 0⟩ := by
  simp [trim, digits]

theorem midpointEven : shouldRoundUp ⟨[50, 53], 2, 1⟩ 1 = false := rfl

theorem carryOverflow (e : Int) :
    roundUp ⟨[57, 57, 53], 3, e⟩ 2 = ⟨[49, 57, 53], 1, e + 1⟩ := rfl

theorem cutZero (bytes : List Nat) (n : Nat) (e : Int) :
    roundDown ⟨bytes, n + 1, e⟩ 0 = ⟨bytes, 0, 0⟩ := by
  simp [roundDown, canRound, trim, digits]

theorem oddMidpoint (e : Int) :
    round ⟨[51,53], 2, e⟩ 1 = ⟨[52,53], 1, e⟩ := by
  simp [round, canRound, shouldRoundUp, roundUp, digits]

end GoLean.Math.Big.DecimalRound
