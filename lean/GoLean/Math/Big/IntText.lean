namespace GoLean.Math.Big.IntText

abbrev Bytes := List Nat

private def ascii (s : String) : Bytes :=
  s.toUTF8.data.toList.map UInt8.toNat

private def digit (i : Nat) : Nat :=
  if i < 10 then 48+i else if i < 36 then 97+i-10 else 65+i-36

private def digits (base : Nat) : Nat → Nat → Bytes → Bytes
  | 0, _, out => out
  | fuel+1, n, out =>
    if n == 0 then out else digits base fuel (n/base) (digit (n%base) :: out)

/-- Go 1.27.0 math/big/natconv.go:292–392. -/
def itoa (n : Nat) (negative : Bool) (base : Int) : Except String Bytes :=
  if base < 2 || base > 62 then .error "invalid base"
  else if n == 0 then .ok [48]
  else
    let out := digits base.toNat (n.log2+1) n []
    .ok (if negative then 45 :: out else out)

def utoa (n : Nat) (base : Int) : Except String Bytes := itoa n false base

/-- Go 1.27.0 math/big/intconv.go:21–40. -/
def intText (value : Option Int) (base : Int) : Except String Bytes :=
  match value with
  | none => .ok (ascii "<nil>")
  | some n => itoa n.natAbs (n < 0) base

def intAppend (value : Option Int) (initial : Bytes) (base : Int) : Except String Bytes :=
  (intText value base).map (initial ++ ·)

def intString (value : Option Int) : Except String Bytes := intText value 10

/-- Go 1.27.0 math/big/intmarsh.go:49–56 and 71–76. -/
def appendText (value : Option Int) (initial : Bytes) : Except String Bytes :=
  intAppend value initial 10

def marshalText (value : Option Int) : Except String Bytes := appendText value []

def marshalJSON (value : Option Int) : Except String Bytes :=
  match value with
  | none => .ok (ascii "null")
  | some n => itoa n.natAbs (n < 0) 10

theorem itoa_invalid (n : Nat) (sign : Bool) : itoa n sign 1 = .error "invalid base" := rfl
theorem utoa_base62 : utoa 61 62 = .ok [90] := rfl
theorem intText_nil (base : Int) : intText none base = .ok [60,110,105,108,62] := rfl
theorem intAppend_nil (initial : Bytes) (base : Int) :
    intAppend none initial base = .ok (initial ++ [60,110,105,108,62]) := rfl
theorem intString_negative : intString (some (-18)) = .ok [45,49,56] := rfl
theorem appendText_nil (initial : Bytes) :
    appendText none initial = .ok (initial ++ [60,110,105,108,62]) := rfl
theorem marshalText_nil : marshalText none = .ok [60,110,105,108,62] := rfl
theorem marshalJSON_nil : marshalJSON none = .ok [110,117,108,108] := rfl

end GoLean.Math.Big.IntText
