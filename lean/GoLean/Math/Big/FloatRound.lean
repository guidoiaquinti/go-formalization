namespace GoLean.Math.Big.FloatRound

structure State where
  form : Nat
  negative : Bool
  precision : Nat
  mode : Nat
  exponent : Int
  accuracy : Int
  mantissa : Nat
  words : Nat

private def maxExp : Int := 2147483647
private def minExp : Int := -2147483648

private def accuracy (above : Bool) : Int :=
  if above then 1 else -1

/-- Go 1.27.0 math/big/float.go:400–510. Models the stored word window
    as a natural number with an explicit limb count. The low sticky bit
    summarizes information strictly below the first discarded bit. -/
def round (width : Nat) (s : State) (sticky : Bool) : State :=
  let exact := {s with accuracy := 0}
  let bits := s.words * width
  if s.form != 1 || bits <= s.precision then exact
  else
    let discarded := bits - s.precision
    let unit := 2 ^ discarded
    let half := unit / 2
    let remainder := s.mantissa % unit
    let q := s.mantissa / unit
    let rbit := decide (remainder >= half)
    let sbit := sticky || remainder % half != 0
    let inexact := rbit || sbit
    let inc := inexact && (match s.mode with
      | 0 => rbit && (sbit || q % 2 == 1)
      | 1 => rbit
      | 2 => false
      | 3 => true
      | 4 => s.negative
      | _ => !s.negative)
    let acc := if inexact then accuracy (inc != s.negative) else 0
    let words := (s.precision + width - 1) / width
    let pad := 2 ^ (words * width - s.precision)
    let rounded := q + if inc then 1 else 0
    if rounded < 2 ^ s.precision then
      {s with accuracy := acc, words, mantissa := rounded * pad}
    else if s.exponent >= maxExp then
      {s with accuracy := acc, words, form := 2, mantissa := (s.mantissa / (2 ^ ((s.words - words) * width))) % pad}
    else
      {s with accuracy := acc, words, exponent := s.exponent + 1, mantissa := rounded / 2 * pad}

/-- Go 1.27.0 math/big/float.go:284–302. Exponent changes outside the
    supported interval stop before rounding or storing the new exponent. -/
def setExpAndRound (width : Nat) (s : State) (exp : Int) (sticky : Bool) : State :=
  if exp < minExp then {s with form := 0, accuracy := accuracy s.negative}
  else if exp > maxExp then {s with form := 2, accuracy := accuracy (!s.negative)}
  else round width {s with form := 1, exponent := exp} sticky

theorem round_nonfinite (width : Nat) (s : State) (sticky : Bool)
    (h : (s.form != 1) = true) : round width s sticky = {s with accuracy := 0} := by
  simp [round, h]

theorem setExpAndRound_above (width : Nat) (s : State) (exp : Int) (sticky : Bool)
    (h : exp > maxExp) :
    setExpAndRound width s exp sticky = {s with form := 2, accuracy := accuracy (!s.negative)} := by
  have hn : ¬ exp < minExp := by
    unfold maxExp at h
    unfold minExp
    omega
  simp [setExpAndRound, h, hn]

end GoLean.Math.Big.FloatRound
