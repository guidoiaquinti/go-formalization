namespace GoLean.Math.Big.VectorArith

private def step (base a b carry : Nat) (subtract : Bool) : Nat × Nat :=
  if subtract then
    let amount := b + carry
    if a < amount then (base + a - amount, 1) else (a - amount, 0)
  else
    let total := a + b + carry
    (total % base, total / base)

private def walk (base : Nat) (subtract : Bool) :
    Nat → Nat → Nat → Nat → Nat × Nat
  | 0, _, _, carry => (0, carry)
  | n+1, a, b, carry =>
    let (word,next) := step base (a % base) (b % base) carry subtract
    let (tail,last) := walk base subtract n (a / base) (b / base) next
    (word + base * tail, last)

/-- Go 1.27.0 math/big/arith.go:63–73. The native addVV has the same
    word and carry contract as the Go fallback for matching lengths. -/
def addVV (width n a b : Nat) : Nat × Nat := walk (2^width) false n a b 0

/-- Go 1.27.0 math/big/arith.go:77–87. -/
def subVV (width n a b : Nat) : Nat × Nat := walk (2^width) true n a b 0

/-- Go 1.27.0 math/big/arith.go:103–142. The carry starts as a full
    word. Empty vectors return that word. A zero carry copies the rest. -/
def addVW (width n a word : Nat) : Nat × Nat := walk (2^width) false n a 0 word

/-- Go 1.27.0 math/big/arith.go:157–196. -/
def subVW (width n a word : Nat) : Nat × Nat := walk (2^width) true n a 0 word

theorem addVV_carry : addVV 8 2 65535 1 = (0,1) := rfl
theorem subVV_borrow : subVV 8 2 0 1 = (65535,1) := rfl

theorem addVW_empty (w a y : Nat) : addVW w 0 a y = (0,y) := rfl
theorem subVW_empty (w a y : Nat) : subVW w 0 a y = (0,y) := rfl
theorem addVW_carry : addVW 8 2 65281 255 = (0,1) := rfl
theorem subVW_borrow : subVW 8 2 0 255 = (65281,1) := rfl

end GoLean.Math.Big.VectorArith
