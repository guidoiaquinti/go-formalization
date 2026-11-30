import Init

namespace GoLean.Math.Big.IntRatGobDecode

structure Integer where
  negative : Bool := false
  magnitude : Nat := 0
deriving Repr, DecidableEq

structure Rational where
  numerator : Integer := {}
  denominator : Integer := {}
deriving Repr, DecidableEq

private def be (bytes : List Nat) : Nat :=
  bytes.foldl (fun n byte => n * 256 + byte) 0

private def update (old : Option α) (value : α) : Option α × String :=
  match old with
  | none => (none, "panic")
  | some _ => (some value, "")

def intGobDecode (z : Option Integer) (buf : List Nat) : Option Integer × String :=
  match buf with
  | [] => update z {}
  | b :: tail =>
    if b / 2 != 1 then (z, s!"Int.GobDecode: encoding version {b / 2} not supported")
    else update z ⟨b % 2 != 0, be tail⟩

def ratGobDecode (wordBits : Nat) (z : Option Rational) (buf : List Nat) :
    Option Rational × String :=
  match buf with
  | [] => update z {}
  | b :: tail =>
    if tail.length < 4 then (z, "Rat.GobDecode: buffer too small")
    else if b / 2 != 1 then (z, s!"Rat.GobDecode: encoding version {b / 2} not supported")
    else
      let size := be (tail.take 4)
      let payload := tail.drop 4
      if size > 2 ^ (wordBits - 1) - 1 - 5 then (z, "Rat.GobDecode: invalid length")
      else if size > payload.length then (z, "Rat.GobDecode: buffer too small")
      else update z ⟨⟨b % 2 != 0, be (payload.take size)⟩,
        ⟨(z.getD {}).denominator.negative, be (payload.drop size)⟩⟩

theorem intGobDecode_empty (z : Integer) :
    intGobDecode (some z) [] = (some {}, "") := rfl

theorem ratGobDecode_keepsDenominatorSign :
    ratGobDecode 64 (some { denominator := ⟨true, 9⟩ }) [2,0,0,0,1,2,3] =
      (some ⟨⟨false,2⟩,⟨true,3⟩⟩, "") := rfl

theorem ratGobDecode_32bitLength (z : Option Rational) :
    ratGobDecode 32 z [2,255,255,255,255] = (z, "Rat.GobDecode: invalid length") := rfl

end GoLean.Math.Big.IntRatGobDecode
