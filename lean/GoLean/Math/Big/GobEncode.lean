import GoLean.Encoding.Binary.EndianPut

namespace GoLean.Math.Big.GobEncode

abbrev Bytes := List (BitVec 8)

private def fixedBE (width word : Nat) : Bytes :=
  (GoLean.Encoding.Binary.putWord true width word (List.replicate width 0)).2

private def minimalBE (word : Nat) : Bytes :=
  if word == 0 then [] else fixedBE ((word.log2+8)/8) word

private def versionSign (negative : Bool) : BitVec 8 := if negative then 3 else 2

/-- Go 1.27.0 src/math/big/intmarsh.go:20–32. -/
def intGobEncode : Option Int → Bytes
  | none => []
  | some n => versionSign (n < 0) :: minimalBE n.natAbs

structure RatWords where
  numerator : Int
  denominatorStorage : Nat

/-- Go 1.27.0 src/math/big/ratmarsh.go:19–40. The zero-value Rat
    has an implicit denominator represented by empty storage. -/
def ratGobEncode : Option RatWords → Bytes
  | none => []
  | some r =>
    let magnitude := minimalBE r.numerator.natAbs
    versionSign (r.numerator < 0) ::
      (fixedBE 4 magnitude.length ++ magnitude ++ minimalBE r.denominatorStorage)

structure FloatWords where
  form : Nat
  negative : Bool
  mode : Nat
  accuracy : Int
  precision : Nat
  exponent : Int
  mantissa : Nat
  storedWords : Nat

/-- Go 1.27.0 src/math/big/floatmarsh.go:21–58 with explicit native word width. -/
def floatGobEncode (wordBytes : Nat) : Option FloatWords → Bytes
  | none => []
  | some f =>
    let mode := (f.mode % 8) * 32
    let accuracy := ((f.accuracy + 1) % 4).toNat * 8
    let form := (f.form % 4) * 2
    let header := [1, BitVec.ofNat 8 (mode+accuracy+form+(if f.negative then 1 else 0))]
    let body := header ++ fixedBE 4 f.precision
    if f.form == 1 then
      let wordBits := 8*wordBytes
      let keep := min f.storedWords ((f.precision + wordBits - 1) % 2^32 / wordBits)
      let top := f.mantissa / 2^((f.storedWords-keep)*wordBits)
      let exp := (BitVec.ofInt 32 f.exponent).toNat
      body ++ fixedBE 4 exp ++ fixedBE (keep*wordBytes) top
    else body

theorem intGobEncode_negative : intGobEncode (some (-256)) = [3,1,0] := rfl

theorem ratGobEncode_zero_storage : ratGobEncode (some ⟨0,0⟩) = [2,0,0,0,0] := rfl

theorem floatGobEncode_nil (width : Nat) : floatGobEncode width none = [] := rfl

end GoLean.Math.Big.GobEncode
