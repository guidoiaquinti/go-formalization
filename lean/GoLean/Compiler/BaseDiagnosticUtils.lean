import GoLean.Compiler.LogoptMetadata

namespace GoLean.Compiler.BaseDiagnosticUtils

open GoLean.Compiler.LogoptMetadata (LogPosition)

/-- Go 1.27.0 cmd/compile/internal/base/timings.go:159–165. -/
def commonPrefix : List Nat → List Nat → List Nat
  | a :: as, b :: bs => if a == b then a :: commonPrefix as bs else []
  | _, _ => []

/-- Pinned timings.go:229–237. ASCII leading controls are consumed by byte.
    Any other UTF-8 or malformed leading byte rejects the numeric prefix. -/
def isNumber (bytes : List Nat) : Bool :=
  match (bytes.dropWhile (· ≤ 32)).head? with
  | none => false
  | some b => (48 ≤ b && b ≤ 57) || b == 46 || b == 45 || b == 43

/-- Pinned print.go:106–110. The base token represents object identity. -/
def sameLine (baseA baseB : Nat) (a b : LogPosition) : Bool :=
  baseA == baseB && a.line == b.line

/-- Pinned print.go:73–75, with the lexicographic comparator reused on XPos base index and packed coordinates. -/
def byPosLen (ids : List Nat) : Nat := ids.length

def byPosLess (a b : LogPosition) : Bool :=
  GoLean.Compiler.LogoptMetadata.byPosLess a b

def byPosSwap (ids : List Nat) (i j : Nat) : List Nat :=
  GoLean.Compiler.LogoptMetadata.byPosSwap ids i j

theorem commonPrefix_cons (byte : Nat) (left right : List Nat) :
    commonPrefix (byte :: left) (byte :: right) = byte :: commonPrefix left right := by
  simp [commonPrefix]
theorem isNumber_sign : isNumber [9,32,43,255] = true := by decide
theorem sameLine_identity : sameLine 0 1 ⟨0,1,3⟩ ⟨0,1,3⟩ = false := rfl
theorem byPosLen_cons (id : Nat) (ids : List Nat) : byPosLen (id::ids) = byPosLen ids + 1 := rfl
theorem byPosLess_baseIndex : byPosLess ⟨0,30,4⟩ ⟨1,9,9⟩ = true := by decide
theorem byPosSwap_distinct : byPosSwap [0,1,2] 0 2 = [2,1,0] := rfl

end GoLean.Compiler.BaseDiagnosticUtils
