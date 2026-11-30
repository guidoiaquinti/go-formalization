import GoLean.Math.Big.NatMul

namespace GoLean.Math.Big.Karatsuba

open NatMul (words pack basicMul basicSqr)

private def parts (w n : Nat) (x : List (BitVec w)) : Int × Int :=
  (Int.ofNat (pack (x.take n)), Int.ofNat (pack (x.drop n)))

/-- Go 1.27.0 math/big/natmul.go:164–252. Products computed in the
    recursive calls are kept as exact integers. The signed middle
    term uses the same difference direction as the native code. -/
def karatsuba (w size : Nat) (x y : List (BitVec w)) : Except String (List (BitVec w)) :=
  let n := y.length
  if x.length != n || size != 2*n then .error "bad karatsuba length"
  else if n < 40 then .ok (basicMul x y)
  else
    let half := (n+1)/2
    let b := Int.ofNat (2^(w*half))
    let (a0,a1) := parts w half x
    let (b0,b1) := parts w half y
    let low := a0*b0
    let high := a1*b1
    let middle := (a0-a1)*(b1-b0) + low + high
    .ok (words w size (low + middle*b + high*b*b).toNat)

/-- Go 1.27.0 math/big/natmul.go:257–325. The middle term uses
    the negative square of the difference of the two halves. -/
def karatsubaSqr (w size : Nat) (x : List (BitVec w)) : Except String (List (BitVec w)) :=
  let n := x.length
  if size != 2*n then .error "bad karatsubaSqr length"
  else if n < 80 then .ok (basicSqr x)
  else
    let half := (n+1)/2
    let b := Int.ofNat (2^(w*half))
    let (a0,a1) := parts w half x
    let low := a0*a0
    let high := a1*a1
    let difference := a0-a1
    let middle := low + high - difference*difference
    .ok (words w size (low + middle*b + high*b*b).toNat)

theorem karatsuba_bad_length (w : Nat) (x y : List (BitVec w))
    (h : x.length ≠ y.length) :
    karatsuba w (2*y.length) x y = .error "bad karatsuba length" := by
  simp [karatsuba,h]

theorem karatsuba_exact_window : karatsuba 8 2 [255] [2] = .ok [254,1] := rfl

theorem karatsubaSqr_bad_window (w : Nat) (x : List (BitVec w))
    (n : Nat) (h : n ≠ 2*x.length) :
    karatsubaSqr w n x = .error "bad karatsubaSqr length" := by
  simp [karatsubaSqr,h]

theorem karatsubaSqr_exact_window : karatsubaSqr 8 2 [255] = .ok [1,254] := rfl

end GoLean.Math.Big.Karatsuba
