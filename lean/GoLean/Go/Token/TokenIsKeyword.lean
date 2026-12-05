import GoLean.Go.Token.Lookup

namespace GoLean.Go.Token

/-- Go 1.27.0 src/go/token/token.go:95–126 and 311–313.
The signed token value is tested against the two iota sentinels. -/
def tokenIsKeyword (tok : Int) : Bool :=
  decide (60 < tok) && decide (tok < 86)

theorem tokenIsKeyword_iff (tok : Int) :
    tokenIsKeyword tok = true ↔ 61 ≤ tok ∧ tok ≤ 85 := by
  simp only [tokenIsKeyword, Bool.and_eq_true, decide_eq_true_eq]
  omega

/-- Go 1.27.0 src/go/token/token.go:25–34 and 301–303. -/
def tokenIsLiteral (tok : Int) : Bool :=
  decide (3 < tok) && decide (tok < 10)

theorem tokenIsLiteral_iff (tok : Int) :
    tokenIsLiteral tok = true ↔ 4 ≤ tok ∧ tok ≤ 9 := by
  simp only [tokenIsLiteral, Bool.and_eq_true, decide_eq_true_eq]
  omega

/-- Go 1.27.0 src/go/token/token.go:36–93, 128–131 and 305–309. -/
def tokenIsOperator (tok : Int) : Bool :=
  (decide (11 < tok) && decide (tok < 59)) || tok == 88

theorem tokenIsOperator_iff (tok : Int) :
    tokenIsOperator tok = true ↔ (12 ≤ tok ∧ tok ≤ 58) ∨ tok = 88 := by
  simp only [tokenIsOperator, Bool.and_eq_true, Bool.or_eq_true, decide_eq_true_eq, beq_iff_eq]
  omega

/-- Go 1.27.0 src/go/token/token.go:253–280. Each alternative
denotes one pinned operator token. The fallback is LowestPrec. -/
def tokenPrecedence : Int → Nat
  | 35 => 1
  | 34 => 2
  | 39 | 44 | 40 | 45 | 41 | 46 => 3
  | 12 | 13 | 18 | 19 => 4
  | 14 | 15 | 16 | 20 | 21 | 17 | 22 => 5
  | _ => 0

theorem tokenPrecedence_range (tok : Int) :
    tokenPrecedence tok ≤ 5 := by
  unfold tokenPrecedence
  split <;> decide

private def spellings : List String :=
  ["ILLEGAL", "EOF", "COMMENT", "", "IDENT", "INT", "FLOAT", "IMAG", "CHAR", "STRING", "", ""] ++
  ["+", "-", "*", "/", "%", "&", "|", "^", "<<", ">>", "&^",
    "+=", "-=", "*=", "/=", "%=", "&=", "|=", "^=", "<<=", ">>=", "&^=",
    "&&", "||", "<-", "++", "--", "==", "<", ">", "=", "!", "!=", "<=", ">=", ":=", "...",
    "(", "[", "{", ",", ".", ")", "]", "}", ";", ":", "", ""] ++ keywordSpellings ++ ["", "", "~"]

/-- Go 1.27.0 src/go/token/token.go:134–250. Empty entries are sentinels. -/
def tokenString (tok : Int) : String :=
  let spelling := if tok < 0 then "" else spellings[tok.toNat]?.getD ""
  if spelling.isEmpty then s!"token({tok})" else spelling

theorem tokenString_negative (tok : Int) (negative : tok < 0) :
    tokenString tok = s!"token({tok})" := by
  simp [tokenString, negative]

theorem tokenString_upper (tok : Int) (outOfBounds : 89 ≤ tok) :
    tokenString tok = s!"token({tok})" := by
  have nonnegative : ¬ tok < 0 := by omega
  have outOfRange : spellings.length ≤ tok.toNat := by
    have length : spellings.length = 89 := by decide
    rw [length]
    omega
  simp [tokenString, nonnegative, List.getElem?_eq_none outOfRange]

private def precedenceByLevel (tok : Int) : Nat :=
  if tok ∈ ([35] : List Int) then 1
  else if tok ∈ ([34] : List Int) then 2
  else if tok ∈ ([39, 40, 41, 44, 45, 46] : List Int) then 3
  else if tok ∈ ([12, 13, 18, 19] : List Int) then 4
  else if tok ∈ ([14, 15, 16, 17, 20, 21, 22] : List Int) then 5
  else 0

/-- Membership in a binary-operator class determines the exact level;
all other signed token values have precedence zero. -/
theorem tokenPrecedence_spec (tok : Int) :
    tokenPrecedence tok = precedenceByLevel tok := by
  unfold tokenPrecedence
  split <;> simp_all [precedenceByLevel, List.mem_cons]

/-- Expected output by pinned token value, including exact fallback text
at the seven reserved iota positions. This table is independent of the
implementation's table and its shared keyword list. -/
private def tokenStrings : List String :=
  ["ILLEGAL", "EOF", "COMMENT", "token(3)", "IDENT", "INT", "FLOAT", "IMAG", "CHAR", "STRING",
   "token(10)", "token(11)", "+", "-", "*", "/", "%", "&", "|", "^", "<<", ">>", "&^",
   "+=", "-=", "*=", "/=", "%=", "&=", "|=", "^=", "<<=", ">>=", "&^=",
   "&&", "||", "<-", "++", "--", "==", "<", ">", "=", "!", "!=", "<=", ">=", ":=", "...",
   "(", "[", "{", ",", ".", ")", "]", "}", ";", ":", "token(59)", "token(60)",
   "break", "case", "chan", "const", "continue", "default", "defer", "else", "fallthrough",
   "for", "func", "go", "goto", "if", "import", "interface", "map", "package", "range",
   "return", "select", "struct", "switch", "type", "var", "token(86)", "token(87)", "~"]

private theorem tokenString_table :
    ∀ index : Fin 89, tokenString index.val =
      (tokenStrings[index.val]?).getD "" := by decide

/-- The finite table gives every in-range result. The signed decimal
fallback applies to all other token values. -/
theorem tokenString_spec (tok : Int) :
    tokenString tok =
      if 0 ≤ tok ∧ tok < 89 then (tokenStrings[tok.toNat]?).getD "" else s!"token({tok})" := by
  by_cases inside : 0 ≤ tok ∧ tok < 89
  · rw [ite_eq_left inside]
    have index : tok.toNat < 89 := by omega
    simpa [Int.toNat_of_nonneg inside.1] using tokenString_table ⟨tok.toNat, index⟩
  · rw [ite_eq_right inside]
    by_cases negative : tok < 0
    · exact tokenString_negative tok negative
    · exact tokenString_upper tok (by omega)

end GoLean.Go.Token
