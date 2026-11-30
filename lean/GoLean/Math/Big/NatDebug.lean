namespace GoLean.Math.Big.NatDebug

private def appendGroups (size : Nat) (digits : List Char) : Nat → List Char
  | 0 => digits
  | count+1 =>
    let left := digits.length-size
    appendGroups size (digits.take left) count ++ digits.drop left ++ ['_']

/-- Go 1.27.0 math/big/natmul.go:334–350. The pinned formatter
    puts an underscore after each word chunk taken from the right. -/
def ifmt (width : Nat) (value : Int) : String :=
  let hex := Nat.toDigits 16 value.natAbs
  let group := width/4
  let count := (hex.length-1)/group
  let sign := if value < 0 then "-" else ""
  sign ++ String.ofList (appendGroups group hex count)

/-- Go 1.27.0 math/big/natmul.go:352–355. -/
def trace (width : Nat) (name : String) (value : Int) : String :=
  name ++ "=" ++ ifmt width value ++ "\n"

theorem ifmt_signed : ifmt 32 (-4294967296) = "-100000000_" := rfl
theorem trace_zero (width : Nat) (name : String) :
    trace width name 0 = name ++ "=" ++ ifmt width 0 ++ "\n" := rfl

end GoLean.Math.Big.NatDebug
