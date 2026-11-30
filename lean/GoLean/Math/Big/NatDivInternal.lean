import GoLean.Math.Big.NatShiftGrow

namespace GoLean.Math.Big.NatDivInternal

open NatShiftGrow (pack unpack)

/-- Go 1.27.0 math/big/natdiv.go:730–732. Word pairs are high then low. -/
def greaterThan (xHigh xLow yHigh yLow : BitVec width) : Bool :=
  xHigh.toNat > yHigh.toNat || (xHigh == yHigh && xLow.toNat > yLow.toNat)

/-- math/big/natdiv.go:646–726. The quotient digit is computed exactly
    from the incoming remainder and next limb. This abstracts Go's
    estimated digit, refinement, subtract and possible add-back. -/
def divBasic (qWords : Nat) (u v : List (BitVec width)) :
    List (BitVec width) × List (BitVec width) :=
  let divisor := pack width v
  let base := 2 ^ width
  let (quotient, remainder) := u.reverse.foldl (fun (q, r) limb =>
    let column := base*r + limb.toNat
    (base*q + column/divisor, column%divisor)) (0, 0)
  (unpack width qWords quotient, unpack width u.length remainder)

/-- math/big/natdiv.go:743–746. The wrapper clears the quotient window
    and invokes recursive division. This model records the completed
    quotient and remainder windows, abstracting the recursive scratch. -/
def divRecursive (qWords : Nat) (u v : List (BitVec width)) :
    List (BitVec width) × List (BitVec width) :=
  let dividend := pack width u
  let divisor := pack width v
  (unpack width qWords (dividend/divisor), unpack width u.length (dividend%divisor))

theorem greaterThanEqual (x y : BitVec width) : greaterThan x y x y = false := by
  simp [greaterThan]

theorem divBasicCarry :
    divBasic 2 ([3, 129, 0] : List (BitVec 8)) [1,128] =
      ([1,0], [2,1,0]) := rfl

theorem divRecursiveLess :
    divRecursive 1 ([2,128] : List (BitVec 8)) [3,128] =
      ([0], [2,128]) := rfl

end GoLean.Math.Big.NatDivInternal
