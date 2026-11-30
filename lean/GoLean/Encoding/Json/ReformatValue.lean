import GoLean.Encoding.Json.ValueTokens
import GoLean.Encoding.Json.Wire.NumberFormat

namespace GoLean.Encoding.Json

structure ReformatOptions where
  html : Bool := false
  js : Bool := false
  allowInvalid : Bool := false
  preserve : Bool := false
  ints : Bool := false
  floats : Bool := false

abbrev ReformatResult := List Nat × Nat × Nat
abbrev ReformatContainer := List Nat → List Nat → Nat → ReformatResult

private def reformatLiteral (dst src literal : List Nat) : ReformatResult :=
  let (n, _) := Wire.consumeLiteral src literal
  if n == literal.length then (dst ++ literal, n, 0)
  else (dst, n, if n == src.length then 1 else 2)

/-- Models scalar formatting and dispatch to the supplied container formatters.
Issue codes denote success, unexpected EOF, and other errors.
https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/encode.go#L668-L711 -/
def reformatValue (opts : ReformatOptions) (dst src : List Nat) (depth : Nat)
    (object array : ReformatContainer) : ReformatResult :=
  match src with
  | [] => (dst, 0, 1)
  | first :: _ =>
    match ValueTokens.normalize first with
    | 110 => reformatLiteral dst src [110, 117, 108, 108]
    | 102 => reformatLiteral dst src [102, 97, 108, 115, 101]
    | 116 => reformatLiteral dst src [116, 114, 117, 101]
    | 34 =>
      let n := Wire.consumeSimpleString src
      if n > 0 then (dst ++ src.take n, n, 0)
      else
        let (out, n, status) := Wire.StringRead.reformatString dst src
          opts.html opts.js opts.allowInvalid opts.preserve
        (out, n, match status with | .ok => 0 | .eof => 1 | _ => 2)
    | 48 =>
      let n := Wire.NumberScan.consumeSimpleNumber src
      if n > 0 && !(opts.ints || opts.floats) then (dst ++ src.take n, n, 0)
      else
        let (out, n, status) := Wire.NumberFormat.reformatNumber dst src opts.ints opts.floats
        (out, n, match status with | .ok => 0 | .eof => 1 | _ => 2)
    | 123 => object dst src depth
    | 91 => array dst src depth
    | _ => (dst, 0, 2)

theorem reformatValue_dispatchesArray (opts : ReformatOptions) (dst tail : List Nat)
    (depth : Nat) (object array : ReformatContainer) :
    reformatValue opts dst (91 :: tail) depth object array = array dst (91 :: tail) depth := rfl

theorem reformatValue_truncatedNull (opts : ReformatOptions) (dst : List Nat)
    (depth : Nat) (object array : ReformatContainer) :
    reformatValue opts dst [110, 117, 108] depth object array = (dst, 3, 1) := rfl

end GoLean.Encoding.Json
