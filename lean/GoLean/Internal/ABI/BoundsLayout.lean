namespace GoLean.Internal.ABI

/-- Size of the common runtime type header at supported pointer widths. -/
def commonSize (ptrSize : Nat) : Nat := 4 * ptrSize + 8 + 8

structure Bounds where
  code : Nat
  signed : Bool
  xIsReg : Bool
  yIsReg : Bool
  xVal : Int
  yVal : Int

private def operandLimit (isReg : Bool) : Int := if isReg then 15 else 31

/-- Packs the code and operand fields in a bounds metadata index. -/
def boundsEncode (b : Bounds) : Except String Nat := do
  if b.xVal < 0 || b.xVal > operandLimit b.xIsReg then
    throw (if b.xIsReg then "bad xReg" else "bad xConst")
  let x := if b.xIsReg then (b.xVal.toNat <<< 3) ||| (if b.signed then 5 else 1)
    else b.xVal.toNat <<< 2
  if b.yVal < 0 || b.yVal > operandLimit b.yIsReg then
    throw (if b.yIsReg then "bad yReg" else "bad yConst")
  let y := (b.yVal.toNat <<< 7) ||| (if b.yIsReg then 2 else 0)
  return (x ||| y) * 9 + b.code

/-- Unpacks nonnegative metadata indices and rejects trailing bits. -/
def boundsDecode (encoded : Nat) : Except String Bounds := do
  let code := encoded % 9
  let packed := encoded / 9
  let xIsReg := packed &&& 1 != 0
  let yIsReg := (packed >>> 1) &&& 1 != 0
  let afterFlags := packed >>> 2
  let signed := xIsReg && afterFlags &&& 1 != 0
  let x := if xIsReg then (afterFlags >>> 1) &&& 15 else afterFlags &&& 31
  let afterX := afterFlags >>> 5
  let yWidth := if yIsReg then 4 else 5
  let y := afterX &&& ((1 <<< yWidth) - 1)
  if afterX >>> yWidth != 0 then throw "BoundsDecode decoding error"
  return ⟨code, signed, xIsReg, yIsReg, Int.ofNat x, Int.ofNat y⟩

theorem commonSize_widths : commonSize 4 = 32 ∧ commonSize 8 = 48 := ⟨rfl,rfl⟩

theorem boundsEncode_flags :
    boundsEncode ⟨8,true,true,false,1,2⟩ = .ok 2429 := rfl

theorem boundsDecode_flags :
    boundsDecode 2429 = .ok ⟨8,true,true,false,1,2⟩ := rfl

end GoLean.Internal.ABI
