namespace GoLean.Go.Types.OperandTypes

private def collect : List (Option α) → Except Unit (List α)
  | [] => .ok []
  | none :: _ => .error ()
  | some typ :: rest => (typ :: ·) <$> collect rest

/-- Go 1.27.0, go/types/assignments.go:281–286. The inner option
distinguishes a nil output slice from a populated slice. An absent
operand pointer panics. Stored type identities are preserved. -/
def operandTypes (operands : List (Option α)) : Except Unit (Option (List α)) :=
  match operands with
  | [] => .ok none
  | _ :: _ => some <$> collect operands

theorem emptyResult : operandTypes ([] : List (Option α)) = .ok none := rfl

private theorem collect_order (types : List α) :
    collect (types.map some) = .ok types := by
  induction types with
  | nil => rfl
  | cons typ rest ih =>
    simp only [List.map_cons, collect, ih]
    rfl

theorem exactProjection (head : α) (tail : List α) :
    operandTypes ((head :: tail).map some) = .ok (some (head :: tail)) := by
  have result := collect_order (head :: tail)
  change some <$> collect ((head :: tail).map some) = _
  rw [result]
  rfl

private theorem collect_nilElement (prefixTypes : List α) (tail : List (Option α)) :
    collect (prefixTypes.map some ++ none :: tail) = .error () := by
  induction prefixTypes with
  | nil => rfl
  | cons typ rest ih =>
    simp only [List.map_cons, List.cons_append, collect, ih]
    rfl

theorem nilElement (prefixTypes : List α) (tail : List (Option α)) :
    operandTypes (prefixTypes.map some ++ none :: tail) = .error () := by
  cases prefixTypes with
  | nil => rfl
  | cons typ rest =>
    change some <$> collect ((typ :: rest).map some ++ none :: tail) = _
    rw [collect_nilElement]
    rfl

end GoLean.Go.Types.OperandTypes
