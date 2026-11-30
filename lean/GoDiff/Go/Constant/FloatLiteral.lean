import GoLean.Go.Constant.FloatLiteral
import GoLean.Math.Big.FloatBinaryFormat
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Constant

private def renderFloat : FloatLiteralResult → String
  | .absent => "nil"
  | .unknown => "unknown"
  | .rational terms => s!"rat:{terms.n}/{terms.d}"
  | .floating value =>
    let bytes := GoLean.Math.Big.FloatBinaryFormat.text value .fractionHex 0
    s!"float:{String.fromUTF8! (ByteArray.mk bytes.toArray)}:{value.precision}"

private def renderPublic : Except String LiteralValue → String
  | .error msg => "panic:" ++ msg
  | .ok .unknown => "unknown"
  | .ok (.integer (.small word)) => s!"small:{word.toInt}"
  | .ok (.integer (.large n)) => s!"wide:{n}"
  | .ok (.integer _) => "unknown"
  | .ok (.floating f) => renderFloat f
  | .ok (.imaginary f) => "complex:small:0:" ++ renderFloat f
  | .ok (.string bytes) => "string:" ++ String.intercalate "," (bytes.map toString)

def main : IO Unit := runTuple fun row => do
  let tag :: reserved :: length :: payload := row |
    throw (IO.userError "expected token, zero, literal length and bytes")
  let lit := (payload.take length.toNat).map Int.toNat
  let value := (payload.drop length.toNat).map Int.toNat
  if tag == 0 then return renderFloat (makeFloatFromLiteral lit)
  let token : LiteralToken := match tag.toNat with
    | 1 => .integer
    | 2 => .floating
    | 3 => .imaginary
    | 4 => .character value.head?
    | 5 => .string (if value.isEmpty then none else some (value.drop 1))
    | _ => .invalid "IDENT"
  return renderPublic (makeFromLiteral lit token reserved.toNat)
