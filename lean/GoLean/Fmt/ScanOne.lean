import GoLean.Fmt.ScanInteger
import GoLean.Fmt.ScanBool
import GoLean.Fmt.ConvertString

namespace GoLean.Fmt

inductive ScanDestination where
  | signed8
  | unsigned8
  | boolean
  | text
  | byteSlice
  | scanner (result : Nat)
  | nonPointer
  | unsupportedPointer

private def scanOneBytes (text : String) : List Nat :=
  text.toUTF8.data.toList.map UInt8.toNat

private def scanOneInt (result : Except ScanIntegerError Int) : Except (List Nat) (List Nat) :=
  match result with
  | .ok value => .ok (scanOneBytes (toString value))
  | .error .eof => .error (scanOneBytes "EOF")
  | .error (.message bytes) => .error bytes
  | .error (.parse name status token) =>
    .error (scanOneBytes ("strconv." ++ name ++ ": parsing \"") ++ token ++
      scanOneBytes (if status == 2 then "\": value out of range" else "\": invalid syntax"))

/-- Go 1.27.0 fmt/scan.go:953–1055. Projects the assigned value or error.
Named types map to the same destination kinds as the sampled built-ins. -/
def ssScanOne (input : List Nat) (verb : Int) (destination : ScanDestination) :
    Except (List Nat) (List Nat) :=
  match destination with
  | .signed8 => scanOneInt (ssScanInt input verb 8)
  | .unsigned8 => scanOneInt (ssScanUint input verb 8)
  | .boolean =>
    let (tag, result, _, _, _, _) := ssScanBool input verb
    if tag == 0 then .ok (scanOneBytes (toString result))
    else if tag == 1 then .error (scanOneBytes "EOF")
    else if tag == 3 then .error (scanOneBytes "syntax error scanning boolean")
    else
      match ssOkVerb verb (scanOneBytes "tv") (scanOneBytes "boolean") with
      | .error msg => .error msg
      | _ => .error []
  | .text | .byteSlice => ssConvertString input verb (input.length+1)
  | .scanner result =>
    if result == 0 then .ok (GoLean.Unicode.Utf8.appendRune [] verb)
    else .error (scanOneBytes (if result == 1 then "unexpected EOF" else "scanner failure"))
  | .nonPointer => .error (scanOneBytes "type not a pointer: int")
  | .unsupportedPointer => .error (scanOneBytes "can't scan type: *[]int")

theorem ssScanOne_scanner_eof (input : List Nat) (verb : Int) :
    ssScanOne input verb (.scanner 1) = .error (scanOneBytes "unexpected EOF") := rfl

end GoLean.Fmt
