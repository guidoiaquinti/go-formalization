import GoLean.Encoding.Json.EncoderDelimWhitespace

namespace GoLean.Encoding.Json

/-- Go 1.27.0 encoding/json/jsontext/encode.go:344–432, 147–167.
Models accumulated output and buffered bytes together, with a successful
writer and default top-level newlines. Optionally space implicit commas. -/
def writeJsontextToken (commaSpace : Bool) (out : List Nat) (stack : TokenStack.Machine)
    (kind : Nat) : Bool × List Nat × TokenStack.Machine :=
  let code := BitVec.ofNat 8 kind
  let staged := TokenStack.mayAppendDelim stack out code
  let staged := appendEncoderWhitespace stack code false commaSpace false staged [] []
  let (bytes, (status, next)) := match kind with
    | 91 => ([91], TokenStack.pushArray stack)
    | 93 => ([93], TokenStack.popArray stack)
    | 110 => ([110, 117, 108, 108], TokenStack.appendLiteral stack)
    | 102 => ([102, 97, 108, 115, 101], TokenStack.appendLiteral stack)
    | 116 => ([116, 114, 117, 101], TokenStack.appendLiteral stack)
    | _ => ([], (TokenStack.Outcome.mismatch, stack))
  if status != .ok then (false, out, stack)
  else (true, staged ++ bytes ++ (if TokenStack.depth next == 1 then [10] else []), next)

theorem writeJsontextToken_invalidPreservesState (space : Bool) (out : List Nat)
    (stack : TokenStack.Machine) :
    writeJsontextToken space out stack 0 = (false, out, stack) := rfl

theorem writeJsontextToken_unmatchedArrayClose (space : Bool) (out : List Nat) :
    writeJsontextToken space out {} 93 = (false, out, {}) := rfl

end GoLean.Encoding.Json
