import GoLean.Go.Types.ExprString

namespace GoLean.Go.Types.InitializerString

open GoLean.Go.Types.ExprString

abbrev Bytes := List Nat

private def writeNames : List Bytes → Bytes
  | [] => []
  | [name] => name
  | name :: next :: rest => name ++ [44, 32] ++ writeNames (next :: rest)

private def names : List (Option Bytes) → Option (List Bytes)
  | [] => some []
  | none :: _ => none
  | some name :: rest => (name :: ·) <$> names rest

private def utf8 (s : String) : Bytes := s.toUTF8.data.toList.map UInt8.toNat

/-- Go 1.27.0, go/types/api.go:460–471. Name bytes are written as stored,
and the right-hand side uses the existing expression writer model. -/
def render (receiver : Option (List (Option Bytes))) (fuel : Nat) (rhs : Expr) :
    Except Unit Bytes :=
  match receiver.bind names with
  | none => .error ()
  | some lhs => .ok (writeNames lhs ++ [32, 61, 32] ++ utf8 (exprString fuel rhs))

private theorem writeNames_join (lhs : List Bytes) :
    writeNames lhs = List.intercalate [44, 32] lhs := by
  induction lhs with
  | nil => rfl
  | cons name tail ih =>
    cases tail with
    | nil => simp [writeNames]
    | cons next rest => simp [writeNames, List.intercalate_cons_cons, ih]

private theorem names_project (lhs : List Bytes) :
    names (lhs.map some) = some lhs := by
  induction lhs with
  | nil => rfl
  | cons name tail ih => simp [names, ih]

theorem nilReceiver (fuel : Nat) (rhs : Expr) : render none fuel rhs = .error () := rfl

theorem nilName (before : List Bytes) (after : List (Option Bytes)) (fuel : Nat) (rhs : Expr) :
    render (some (before.map some ++ none :: after)) fuel rhs = .error () := by
  have missing : names (before.map some ++ none :: after) = none := by
    induction before with
    | nil => rfl
    | cons name tail ih => simp [names, ih]
  simp [render, missing]

theorem framing (lhs : List Bytes) (fuel : Nat) (rhs : Expr) :
    render (some (lhs.map some)) fuel rhs =
      .ok (List.intercalate [44, 32] lhs ++ [32, 61, 32] ++
        (exprString fuel rhs).toUTF8.data.toList.map UInt8.toNat) := by
  simp [render, names_project, writeNames_join, utf8]

end GoLean.Go.Types.InitializerString
