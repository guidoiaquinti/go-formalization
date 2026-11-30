namespace GoLean.Math.Big.FloatValidate

private def hex (n : Nat) : List Char := Nat.toDigits 16 n

private def diagnostic (width words mantissa : Nat) (negative : Bool) (exponent : Int) : String :=
  let top := mantissa / 2 ^ ((words - 1) * width)
  let digits := String.ofList (((hex mantissa).reverse.dropWhile (· == '0')).reverse)
  let sign := if negative then "-" else ""
  let plus := if exponent >= 0 then "+" else ""
  s!"msb not set in last word 0x{String.ofList (hex top)} of {sign}0x.{digits}p{plus}{exponent}"

/-- Go 1.27.0 math/big/float.go:374–390, and ftoa.go:425–450 for
    the hexadecimal diagnostic. Length is distinct from magnitude. -/
def validate0 (width form precision words mantissa : Nat) (negative : Bool)
    (exponent : Int) : String :=
  if form != 1 then ""
  else if words == 0 then "nonzero finite number with empty mantissa"
  else if mantissa < 2 ^ (words * width - 1) then
    diagnostic width words mantissa negative exponent
  else if precision == 0 then "zero precision finite number"
  else ""

/-- Go 1.27.0 math/big/float.go:20,364–372. The pinned production
    debug flag is false, so validation panics before reading any field. -/
def validate : Except String Unit := .error "validate called but debugFloat is not set"

theorem validate_production :
    validate = .error "validate called but debugFloat is not set" := rfl

theorem validate0_empty_before_precision (width : Nat) (negative : Bool) (exponent : Int) :
    validate0 width 1 0 0 0 negative exponent = "nonzero finite number with empty mantissa" := rfl

theorem validate0_msb_before_precision :
    validate0 64 1 0 1 24 true (-1) = "msb not set in last word 0x18 of -0x.18p-1" := rfl

end GoLean.Math.Big.FloatValidate
