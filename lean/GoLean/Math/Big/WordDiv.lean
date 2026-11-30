import GoLean.Math.Big.NatStorage

namespace GoLean.Math.Big.WordDiv

private def normalization (width divisor : Nat) : Nat := 2 ^ (width - (divisor.log2 + 1))

/-- Go 1.27.0 math/big/arith.go:332–338. The divisor is nonzero. -/
def reciprocalWord (width divisor : Nat) : Nat :=
  let b := 2^width
  (b*b-1) / (divisor * normalization width divisor) - b

/-- Go 1.27.0 math/big/arith.go:273–330. Inputs satisfy hi < divisor
    and the reciprocal matches the normalized divisor. -/
def divWW (width hi lo divisor reciprocal : Nat) : Nat × Nat :=
  let b := 2^width
  let k := normalization width divisor
  let x := (hi*b + lo) * k
  let d := divisor*k
  let estimate := (((reciprocal+b)*(x/b) + x%b)/b)
  let trial := x-estimate*d
  let (q,r) := if trial >= b then (estimate+1,trial-d) else (estimate,trial)
  if r >= d then (q+1,(r-d)/k) else (q,r/k)

private def walk (width divisor reciprocal : Nat) :
    Nat → List (BitVec width) → List (BitVec width) → List (BitVec width) × Nat
  | rem, [], acc => (acc,rem)
  | rem, word :: rest, acc =>
    let (q,r) := divWW width rem word.toNat divisor reciprocal
    walk width divisor reciprocal r rest (BitVec.ofNat width q :: acc)

/-- Go 1.27.0 math/big/natdiv.go:579–592. The quotient window is
    filled from high to low, so exact in-place operation is valid. -/
def divWVW (width hi divisor : Nat) (x : List (BitVec width)) : List (BitVec width) × Nat :=
  walk width divisor (reciprocalWord width divisor) hi x.reverse []

/-- Go 1.27.0 math/big/natdiv.go:550–566. -/
def natDivW (z : NatStorage w) (x : List (BitVec w)) (divisor : Nat) :
    Except String (NatStorageResult w × Nat) :=
  if divisor == 0 then .error "division by zero"
  else if divisor == 1 || x.isEmpty then .ok (natSet z x,0)
  else
    let (q,r) := divWVW w 0 divisor x
    let written := natSet z q
    .ok ({written with slice := (natNorm written.slice).slice},r)

/-- Go 1.27.0 math/big/natdiv.go:570–575. -/
def natModW (w : Nat) (x : List (BitVec w)) (divisor : Nat) : Nat :=
  (divWVW w 0 divisor x).2

theorem reciprocalWord_two : reciprocalWord 8 2 = 255 := rfl
theorem divWW_normalizes : divWW 8 1 17 7 (reciprocalWord 8 7) = (39,0) := rfl
theorem divWVW_empty (w hi divisor : Nat) : divWVW w hi divisor [] = ([],hi) := rfl
theorem natDivW_zero (z : NatStorage w) (x : List (BitVec w)) :
    natDivW z x 0 = .error "division by zero" := rfl
theorem natModW_empty (w divisor : Nat) : natModW w [] divisor = 0 := rfl

end GoLean.Math.Big.WordDiv
