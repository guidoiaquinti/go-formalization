import GoLean.Encoding.Json.ComposeOptions
import GoLean.Strconv.QuoteRune
import GoDiff.Math.Bits.Tuple

open GoLean.Encoding.Json.ComposeOptions

private def ascii (text : String) : List Nat := text.toUTF8.data.toList.map UInt8.toNat

private def text (data : Bytes) : String :=
  "x" ++ String.ofList (data.flatMap fun byte =>
    (GoLean.Strconv.QuoteRune.hexDigits 2 byte).map Char.ofNat)

private def describe (state : Option Options) : String :=
  match state with
  | none => "nil"
  | some s => String.intercalate " " [
      toString s.flags.presence.toNat, toString s.flags.values.toNat, text s.indent,
      text s.prefixBytes, toString s.byteLimit, toString s.depth, toString s.marshaler,
      toString s.unmarshaler, text s.format]

def main : IO Unit := runTuple fun row => do
  let receiver :: initP :: initV :: srcP :: srcV :: rawFlag :: number :: depth ::
      enable :: first :: second :: third :: options :: request :: throws :: raw := row
    | throw (IO.userError "expected option sequence and query fields")
  let initP ← wordInput 64 initP
  let initV ← wordInput 64 initV
  let srcP ← wordInput 64 srcP
  let srcV ← wordInput 64 srcV
  let rawFlag ← wordInput 64 rawFlag
  let data ← raw.mapM fun byte => (·.toNat) <$> wordInput 8 byte
  let initial : Options := ⟨⟨initP, initV⟩, ascii "a", ascii "b", 17, 19, 1, 2, ascii "first"⟩
  let other : Options := ⟨⟨srcP, srcV⟩, ascii "c", ascii "d", -13, -17, 3, 4, ascii "second"⟩
  let makeSource : Int → Source
    | 1 => .bools rawFlag
    | 2 => .formatSupport (enable == 1)
    | 3 => .indent data
    | 4 => .indentPrefix data
    | 5 => .byteLimit number
    | 6 => .depthLimit depth
    | 7 => .structure (some other)
    | 8 => .structure none
    | 9 => .unknown
    | 10 => .structure (some initial)
    | _ => .missing
  let selectQuery : Query := match request with
    | 0 => .bools 262144
    | 1 => .bools 2048
    | 2 => .formatSupport
    | 3 => .indent
    | 4 => .indentPrefix
    | 5 => .byteLimit
    | 6 => .depthLimit
    | _ => .unknown
  let joined := join (if receiver == 0 then none else some initial) ([first, second, third].map makeSource)
  let queried := getOption (makeSource options) (if throws == 1 then .error "setter" else .ok selectQuery)
  let result := match queried.outcome with
    | .error why => why
    | .ok (.boolean value, found) => s!"{value} {found}"
    | .ok (.number value, found) => s!"{value} {found}"
    | .ok (.bytes value, found) => s!"{text value} {found}"
  return s!"{joined.status} {describe joined.state}|{queried.called} {result}"
