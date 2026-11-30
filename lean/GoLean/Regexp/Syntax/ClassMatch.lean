namespace GoLean.Regexp.Syntax

structure ClassExpr where
  op : BitVec 8
  runes : List Int

/-- Go 1.27.0 parse.go:1302–1307 and regexp.go:33–46.
An absent result represents a receiver dereference panic. -/
def isCharClass (expr : Option ClassExpr) : Option Bool := do
  let re ← expr
  return (re.op == 3 && re.runes.length == 1) || re.op == 4 || re.op == 5 || re.op == 6

private def matchRangeList (query : Int) : List Int → Option Bool
  | [] => some false
  | [lo] => if lo ≤ query then none else some false
  | lo :: hi :: rest =>
    if lo ≤ query ∧ query ≤ hi then some true else matchRangeList query rest

/-- Go 1.27.0 parse.go:1310–1326. A trailing lower bound panics only
when reached and its comparison succeeds. -/
def matchRune (expr : Option ClassExpr) (query : Int) : Option Bool := do
  let re ← expr
  match re.op.toNat with
  | 3 => return match re.runes with
    | [literal] => literal == query
    | _ => false
  | 4 => matchRangeList query re.runes
  | 5 => return query != 10
  | 6 => return true
  | _ => return false

theorem isCharClass_literal (runes : List Int) :
    isCharClass (some ⟨3, runes⟩) = some (runes.length == 1) := by
  simp [isCharClass]

theorem isCharClass_ranges (runes : List Int) :
    isCharClass (some ⟨4, runes⟩) = some true := rfl

private theorem matchRangeList_pairs (query : Int) (pairs : List (Int × Int)) :
    matchRangeList query (pairs.flatMap fun p => [p.1, p.2]) =
      some (pairs.any fun p => p.1 ≤ query && query ≤ p.2) := by
  induction pairs with
  | nil => rfl
  | cons head tail ih =>
    simp only [List.flatMap_cons, List.cons_append, List.nil_append, matchRangeList, List.any_cons]
    by_cases inside : head.1 ≤ query ∧ query ≤ head.2
    · simp [inside.1, inside.2]
    · simp [inside, ih]

theorem matchRune_pairs (query : Int) (pairs : List (Int × Int)) :
    matchRune (some ⟨4, pairs.flatMap fun p => [p.1, p.2]⟩) query =
      some (pairs.any fun p => p.1 ≤ query && query ≤ p.2) :=
  matchRangeList_pairs query pairs

theorem matchRune_oddTail (lo query : Int) :
    matchRune (some ⟨4, [lo]⟩) query = (if lo ≤ query then none else some false) := rfl

end GoLean.Regexp.Syntax
