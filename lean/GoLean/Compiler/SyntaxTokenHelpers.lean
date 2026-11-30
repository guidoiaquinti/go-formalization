import Init.Data.BitVec.Basic

namespace GoLean.Compiler.SyntaxTokenHelpers

private def tokenText : List String := [
  "EOF", "name", "literal", "op", "op=", "opop", "=", ":=", "<-", "*",
  "(", "[", "{", ")", "]", "}", ",", ";", ":", ".", "...",
  "break", "case", "chan", "const", "continue", "default", "defer", "else",
  "fallthrough", "for", "func", "go", "goto", "if", "import", "interface",
  "map", "package", "range", "return", "select", "struct", "switch", "type", "var", ""]

private def operatorText : List String := [
  ":", "!", "<-", "~", "||", "&&", "==", "!=", "<", "<=", ">", ">=", "+", "-",
  "|", "^", "*", "/", "%", "&", "&^", "<<", ">>"]

private def lookup (table : List String) (id : Nat) : Option String :=
  if id = 0 then none else table[id-1]?

/-- Go 1.27.0 cmd/compile/internal/syntax/token_string.go:64–70. -/
def tokenString (id : Nat) : String :=
  (lookup tokenText id).getD s!"token({id})"

/-- Pinned operator_string.go:40–46. -/
def operatorString (id : Nat) : String :=
  (lookup operatorText id).getD s!"Operator({id})"

/-- Pinned scanner.go:398–400, for valid generated table indices. -/
def fastTokenString (id : Nat) : Option String := lookup tokenText id

/-- Pinned tokens.go:91–93. A shift by at least 64 contributes no bits. -/
def tokenContains (set : BitVec 64) (id : Nat) : Bool := set.toNat.testBit id

/-- Pinned scanner.go:420–422. Byte inputs and length represent an ordinary identifier. -/
def keywordHash (first second length : Nat) : Nat :=
  ((((first * 16) ^^^ second) + length) % 64)

def lower (c : BitVec 32) : BitVec 32 := c ||| 32

def isLetter (c : BitVec 32) : Bool :=
  (97 ≤ (lower c).toInt && (lower c).toInt ≤ 122) || c == 95

def isDecimal (c : BitVec 32) : Bool := 48 ≤ c.toInt && c.toInt ≤ 57

def isHex (c : BitVec 32) : Bool :=
  isDecimal c || (97 ≤ (lower c).toInt && (lower c).toInt ≤ 102)

theorem tokenString_sentinel : tokenString 47 = "" ∧ tokenString 48 = "token(48)" := by decide
theorem operatorString_fallback : operatorString 24 = "Operator(24)" := by decide
theorem fastTokenString_punctuation : fastTokenString 21 = some "..." := by decide
theorem tokenContains_edge : tokenContains 0x8000000000000000 63 = true ∧ tokenContains 0x8000000000000000 64 = false := by decide
theorem keywordHash_precedence : keywordHash 99 111 5 = 36 := by decide
theorem lower_digit : lower 48 = 48 ∧ lower 65 = 97 := by decide
theorem isLetter_underscore : isLetter 95 = true ∧ isLetter 233 = false := by decide
theorem isDecimal_ascii : isDecimal 57 = true ∧ isDecimal 1633 = false := by decide
theorem isHex_ascii : isHex 70 = true ∧ isHex 71 = false := by decide

end GoLean.Compiler.SyntaxTokenHelpers
