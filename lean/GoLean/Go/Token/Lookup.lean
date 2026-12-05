import GoLean.Go.Types.ValidName

namespace GoLean.Go.Token

/-- The order follows Go 1.27.0 src/go/token/token.go:95–126. -/
def keywordSpellings : List String := [
  "break", "case", "chan", "const", "continue", "default", "defer", "else", "fallthrough",
  "for", "func", "go", "goto", "if", "import", "interface", "map", "package", "range",
  "return", "select", "struct", "switch", "type", "var"]

def keywordTable : List (List Nat × Nat) :=
  keywordSpellings.zipIdx |>.map fun (word, index) => (word.toList.map Char.toNat, 61 + index)

theorem keywordTable_count : keywordTable.length = 25 := rfl

/-- Go 1.27.0 src/go/token/token.go:284–297. The keys are exact byte
sequences, so the caller may pass invalid UTF-8. -/
def tokenLookup (ident : List Nat) : Nat :=
  ((keywordTable.find? fun entry => entry.1 == ident).map Prod.snd).getD 4

theorem tokenLookup_keyword (ident : List Nat) (entry : List Nat × Nat)
    (found : keywordTable.find? (fun candidate => candidate.1 == ident) = some entry) :
    tokenLookup ident = entry.2 := by simp [tokenLookup, found]

theorem tokenLookup_fallback (ident : List Nat)
    (missing : keywordTable.find? (fun entry => entry.1 == ident) = none) :
    tokenLookup ident = 4 := by simp [tokenLookup, missing]

/-- Go 1.27.0 src/go/token/token.go:321–326. Reuses the byte
keys of the keyword table. -/
def isKeyword (name : List Nat) : Bool :=
  (keywordTable.find? fun entry => entry.1 == name).isSome

theorem isKeyword_found (name : List Nat) (entry : List Nat × Nat)
    (found : keywordTable.find? (fun candidate => candidate.1 == name) = some entry) :
    isKeyword name = true := by simp [isKeyword, found]

theorem isKeyword_missing (name : List Nat)
    (missing : keywordTable.find? (fun entry => entry.1 == name) = none) :
    isKeyword name = false := by simp [isKeyword, missing]

/-- Go 1.27.0 src/go/token/token.go:328–340. The rune loop is shared
with the go/types valid-name predicate, which accepts the empty string. -/
def isIdentifier (name : List Nat) : Bool :=
  !name.isEmpty && !isKeyword name && GoLean.Go.Types.ValidName.isValidName name

theorem isIdentifier_empty : isIdentifier [] = false := rfl
theorem isIdentifier_keyword (name : List Nat) (keyword : isKeyword name = true) :
    isIdentifier name = false := by simp [isIdentifier, keyword]

end GoLean.Go.Token
