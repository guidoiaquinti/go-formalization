import GoLean.Fmt.ScanCharacter
import GoLean.Fmt.ScanNumber
import GoLean.Fmt.ScannerBase
import GoLean.Fmt.SkipSpace
import GoLean.Strconv.ParseIntegers

namespace GoLean.Fmt

inductive ScanIntegerError where
  | eof
  | message (bytes : List Nat)
  | parse (name : String) (status : Nat) (token : List Nat)

private def intScanBytes (s : String) : List Nat :=
  s.toUTF8.data.toList.map UInt8.toNat

private def scanIntegerToken (input : List Nat) (verb : Int) (signed : Bool) :
    Except ScanIntegerError (Nat × List Nat) := do
  let (failed, _, rest, eof) := ssSkipSpace input false false false (input.length+1)
  if failed then throw (.message (intScanBytes "unexpected newline"))
  if eof then throw .eof
  let (base, digits) ← (ssGetBase verb).mapError .message
  if verb == 85 then
    match rest with
    | 85 :: 43 :: body =>
      let (status, _, token, _, _) := ssScanNumber (intScanBytes digits) body [] (body.length+1) false
      if status == 1 then throw .eof
      if status != 0 then throw (.message (intScanBytes "expected integer"))
      return (base, token)
    | _ => throw (.message (intScanBytes "bad unicode format "))
  let hasSign := signed && (rest.head? == some 43 || rest.head? == some 45)
  let signBytes := if hasSign then rest.take 1 else []
  let body := rest.drop signBytes.length
  let (base, digits, prefixBytes, found) :=
    if verb == 118 then
      let (digits, found, prefixBytes, _) := ssScanBasePrefix body
      (0, digits, prefixBytes, found)
    else (base, digits, [], false)
  let body := body.drop prefixBytes.length
  let (status, _, token, _, _) :=
    ssScanNumber (intScanBytes digits) body (signBytes ++ prefixBytes) (body.length+1) found
  if status == 1 then throw .eof
  if status != 0 then throw (.message (intScanBytes "expected integer"))
  return (base, token)

private def checkIntegerStatus (name : String) (token : List Nat)
    (status : GoLean.Strconv.ParseIntegers.Status) : Except ScanIntegerError Unit :=
  match status with
  | .ok => .ok ()
  | .range => .error (.parse name 2 token)
  | _ => .error (.parse name 1 token)

private def scanIntegerCharacter (input : List Nat) (size : Nat) :
    Except ScanIntegerError Int :=
  let (status, rune, _, _) := ssScanRune input size true
  if status == 1 then .error .eof
  else if status == 2 then .error (.message
    (GoLean.Unicode.Utf8.appendRune (intScanBytes "overflow on character value ") rune))
  else .ok rune

/-- Go 1.27.0 fmt/scan.go:638–668. Input is a string-backed scanner
without an argument limit. The wrapper projects final value and errors. -/
def ssScanInt (input : List Nat) (verb : Int) (size : Nat) : Except ScanIntegerError Int := do
  if verb == 99 then return ← scanIntegerCharacter input size
  let (base, token) ← scanIntegerToken input verb true
  let (value, status) := GoLean.Strconv.ParseIntegers.parseInt 64 token base 64
  checkIntegerStatus "ParseInt" token status
  let half : Int := 2^(size-1)
  if value < -half || value ≥ half then
    throw (.message (intScanBytes "integer overflow on token " ++ token))
  return value

/-- Go 1.27.0 fmt/scan.go:671–697. Unsigned scanning accepts no sign
in the numeric path but uses signed-width character scanning for c. -/
def ssScanUint (input : List Nat) (verb : Int) (size : Nat) : Except ScanIntegerError Int := do
  if verb == 99 then return ← scanIntegerCharacter input size
  let (base, token) ← scanIntegerToken input verb false
  let (value, status) := GoLean.Strconv.ParseIntegers.parseUint 64 token base 64
  checkIntegerStatus "ParseUint" token status
  if value ≥ 2^size then
    throw (.message (intScanBytes "unsigned integer overflow on token " ++ token))
  return value

theorem ssScanInt_empty_char (size : Nat) : ssScanInt [] 99 size = .error .eof := rfl
theorem ssScanUint_empty_char (size : Nat) : ssScanUint [] 99 size = .error .eof := rfl

end GoLean.Fmt
