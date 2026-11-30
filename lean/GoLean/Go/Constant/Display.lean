import GoLean.Go.Constant.StringValues

namespace GoLean.Go.Constant

abbrev QuotedRunes := List Nat

def reversePieces (pieces : List StringBytes) : List StringBytes := pieces.reverse

/-- Descend right first and thread the already appended pieces through the left subtree. -/
def appendReversePieces : StringTree → List StringBytes → List StringBytes
  | .leaf value, initial => initial ++ [value]
  | .concat left right, initial => appendReversePieces left (appendReversePieces right initial)

/-- Go 1.27.0 delegates quoting; each element represents one rune of the quoted result. -/
def stringDisplay (quoted : QuotedRunes) : QuotedRunes :=
  if quoted.length > 72 then quoted.take 69 ++ [46, 46, 46] else quoted

def stringExactDisplay (quoted : QuotedRunes) : QuotedRunes := quoted

def complexDisplay (real imaginary : QuotedRunes) : QuotedRunes :=
  [40] ++ real ++ [32, 43, 32] ++ imaginary ++ [105, 41]

def complexExactDisplay (real imaginary : QuotedRunes) : QuotedRunes :=
  [40] ++ real ++ [32, 43, 32] ++ imaginary ++ [105, 41]

theorem reversePieces_pair (a b : StringBytes) : reversePieces [a, b] = [b, a] := rfl
theorem appendReversePieces_pair (a b : StringBytes) (initial : List StringBytes) :
    appendReversePieces (.concat (.leaf a) (.leaf b)) initial = initial ++ [b, a] := by
  simp [appendReversePieces, List.append_assoc]
theorem stringDisplay_long (q : QuotedRunes) (h : 72 < q.length) :
    stringDisplay q = q.take 69 ++ [46, 46, 46] := by simp [stringDisplay, h]
theorem stringExactDisplay_delegates (q : QuotedRunes) : stringExactDisplay q = q := rfl
theorem complexDisplay_parts (re im : QuotedRunes) :
    complexDisplay re im = [40] ++ re ++ [32, 43, 32] ++ im ++ [105, 41] := rfl
theorem complexExactDisplay_parts (re im : QuotedRunes) :
    complexExactDisplay re im = [40] ++ re ++ [32, 43, 32] ++ im ++ [105, 41] := rfl

end GoLean.Go.Constant
