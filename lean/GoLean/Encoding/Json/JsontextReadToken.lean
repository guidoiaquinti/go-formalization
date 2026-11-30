import GoLean.Encoding.Json.TokenStack
import GoLean.Encoding.Json.Wire.Lexical

namespace GoLean.Encoding.Json

def readJsontextTokenAt (input : List Nat) (pos kind : Nat) (stack : TokenStack.Machine) :
    Except String (Nat × Nat × TokenStack.Machine) := do
  let tail := input.drop pos
  let size := match kind with
    | 110 => Wire.consumeNull tail
    | 116 => Wire.consumeTrue tail
    | 102 => Wire.consumeFalse tail
    | 91 | 93 => 1
    | _ => 0
  if size == 0 then throw "syntax"
  let (outcome, next) := match kind with
    | 91 => TokenStack.pushArray stack
    | 93 => TokenStack.popArray stack
    | _ => TokenStack.appendLiteral stack
  if outcome != .ok then throw "syntax"
  return (kind, pos + size, next)

/-- Go 1.27.0 encoding/json/jsontext/decode.go:469–664.
Uncached buffered path for complete null and Boolean literals and array tokens.
The offset is the last committed byte. Failures return only a coarse category. -/
def readJsontextToken (input : List Nat) (offset : Nat) (stack : TokenStack.Machine) :
    Except String (Nat × Nat × TokenStack.Machine) := do
  let unread := input.drop offset
  let start := offset + Wire.consumeWhitespace unread
  let some first := input[start]? |
    throw (if TokenStack.depth stack == 1 then "eof" else "syntax")
  let delim := if first == 44 || first == 58 then first else 0
  let pos := if delim == 0 then start
    else start + 1 + Wire.consumeWhitespace (input.drop (start + 1))
  let some kind := input[pos]? | throw "syntax"
  if TokenStack.needDelim stack (BitVec.ofNat 8 kind) != delim then throw "syntax"
  readJsontextTokenAt input pos kind stack

theorem readJsontextToken_missingComma (stack : TokenStack.Machine)
    (needsComma : TokenStack.needDelim stack 116 = 44) :
    readJsontextToken [32, 116, 114, 117, 101] 0 stack = .error "syntax" := by
  change (if TokenStack.needDelim stack 116 != 0 then Except.error "syntax" else _) =
    Except.error "syntax"
  rw [needsComma]
  rfl

theorem readJsontextToken_empty (stack : TokenStack.Machine) :
    readJsontextToken [] 0 stack =
      .error (if TokenStack.depth stack == 1 then "eof" else "syntax") := rfl

end GoLean.Encoding.Json
