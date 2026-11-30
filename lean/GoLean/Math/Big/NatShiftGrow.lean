import GoLean.Math.Big.NatStorage

namespace GoLean.Math.Big.NatShiftGrow

def unpack (width count magnitude : Nat) : List (BitVec width) :=
  match count with
  | 0 => []
  | n+1 => BitVec.ofNat width magnitude :: unpack width n (magnitude / 2^width)

def pack (width : Nat) : List (BitVec width) → Nat
  | [] => 0
  | word :: tail => word.toNat + 2^width * pack width tail

private def write (z : NatStorage w) (n value : Nat) (normalize : Bool) : NatStorageResult w :=
  let result := natSet z (unpack w n value)
  if normalize then {result with slice := (natNorm result.slice).slice} else result

private def empty (z : NatStorage w) : NatStorageResult w := ⟨{z with length := 0},true⟩

/-- Go 1.27.0 math/big/nat.go:433–461. The nontrivial path uses an extra
    carry word, even when the word becomes invisible after normalization. -/
def natLsh (z : NatStorage w) (x : List (BitVec w)) (shift : Nat)
    (aliases : Bool) : NatStorageResult w :=
  if shift == 0 && aliases && z.length == x.length then ⟨z,true⟩
  else if shift == 0 && !aliases then natSet z x
  else if x.isEmpty then empty z
  else write z (x.length + shift/w + 1) (pack w x * 2^shift) true

/-- Go 1.27.0 math/big/nat.go:464–489. A full-word drop reduces the
    destination window before the remaining shift and normalization. -/
def natRsh (z : NatStorage w) (x : List (BitVec w)) (shift : Nat)
    (aliases : Bool) : NatStorageResult w :=
  if shift == 0 && aliases && z.length == x.length then ⟨z,true⟩
  else if shift == 0 && !aliases then natSet z x
  else
    let n := x.length - shift/w
    if n == 0 then empty z else write z n (pack w x / 2^shift) true

/-- Go 1.27.0 math/big/nat.go:491–519. Clearing a bit past the current
    length does not allocate space for it. The invalid bit value panics. -/
def natSetBit (z : NatStorage w) (x : List (BitVec w)) (i b : Nat) :
    Except String (NatStorageResult w) :=
  let j := i/w
  let value := pack w x
  let mask := 2^i
  let existing := value / mask % 2
  match b with
  | 0 =>
    if j >= x.length then .ok (natSet z x)
    else .ok (write z x.length (value - mask*existing) true)
  | 1 =>
    .ok (write z (max x.length (j+1)) (value + mask*(1-existing)) false)
  | _ => .error "set bit is not 0 or 1"

theorem natLsh_zero_copy (z : NatStorage w) (x : List (BitVec w)) :
    natLsh z x 0 false = natSet z x := rfl

theorem natRsh_zero_copy (z : NatStorage w) (x : List (BitVec w)) :
    natRsh z x 0 false = natSet z x := rfl

theorem natSetBit_bad_value (z : NatStorage w) (x : List (BitVec w)) (i b : Nat) :
    natSetBit z x i (b+2) = .error "set bit is not 0 or 1" := rfl

end GoLean.Math.Big.NatShiftGrow
