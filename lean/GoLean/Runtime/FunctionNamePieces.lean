import GoLean.Runtime.FunctionName

namespace GoLean.Runtime.FunctionNamePieces

open GoLean.Runtime.FunctionName (Balanced)

structure Pieces where
  first : String
  second : String
  third : String
  fourth : String
  fifth : String
  deriving DecidableEq, Repr

private def outside : List Char → List Char × Option (List Char)
  | [] => ([], none)
  | c :: tail =>
    if c == '[' then ([], some tail)
    else let (text, group) := outside tail; (c :: text, group)

private def finishGroup (depth : Nat) : List Char → Option (List Char)
  | [] => none
  | c :: tail =>
    if c == '[' then finishGroup (depth + 1) tail
    else if c == ']' then
      if depth == 1 then some tail else finishGroup (depth - 1) tail
    else finishGroup depth tail

/-- Go 1.27.0 runtime/traceback.go:744–816 on balanced diagnostic names
with at most two outer bracket groups. Outputs the separate printable pieces. -/
def funcNamePiecesForPrint (name : String) : Pieces :=
  let plain := ⟨name, "", "", "", ""⟩
  match outside name.toList with
  | (head, some first) =>
    match finishGroup 1 first with
    | none => plain
    | some remainder =>
      match outside remainder with
      | (tail, none) => ⟨String.ofList head, "[...]", String.ofList tail, "", ""⟩
      | (middle, some second) =>
        match finishGroup 1 second with
        | some tail => ⟨String.ofList head, "[...]", String.ofList middle, "[...]", String.ofList tail⟩
        | none => plain
  | (_, none) => plain

private theorem outsidePlain (text : List Char) (left : '[' ∉ text) :
    outside text = (text, none) := by
  induction text with
  | nil => rfl
  | cons c tail ih =>
    simp only [List.mem_cons, not_or] at left
    have neq : c ≠ '[' := Ne.symm left.1
    simp [outside, neq, ih left.2]

private theorem outsideOpening (text rest : List Char) (left : '[' ∉ text) :
    outside (text ++ '[' :: rest) = (text, some rest) := by
  induction text with
  | nil => simp [outside]
  | cons c tail ih =>
    simp only [List.mem_cons, not_or] at left
    have neq : c ≠ '[' := Ne.symm left.1
    simp [outside, neq, ih left.2]

private theorem finishBalanced {text : List Char} (balanced : Balanced text)
    (depth : Nat) (positive : 0 < depth) (rest : List Char) :
    finishGroup depth (text ++ rest) = finishGroup depth rest := by
  induction balanced generalizing depth rest with
  | empty => rfl
  | text c tail left right _ ih =>
    simpa [finishGroup, left, right] using ih depth positive rest
  | group body tail _ _ bodyIH tailIH =>
    calc
      finishGroup depth (('[' :: (body ++ ']' :: tail)) ++ rest) =
          finishGroup (depth + 1) (body ++ ']' :: (tail ++ rest)) := by
        simp [finishGroup, List.append_assoc]
      _ = finishGroup (depth + 1) (']' :: (tail ++ rest)) :=
        bodyIH (depth + 1) (Nat.zero_lt_succ depth) _
      _ = finishGroup depth (tail ++ rest) := by simp [finishGroup, Nat.ne_of_gt positive]
      _ = finishGroup depth rest := tailIH depth positive rest

private theorem finishOuter (body rest : List Char) (balanced : Balanced body) :
    finishGroup 1 (body ++ ']' :: rest) = some rest := by
  rw [finishBalanced balanced 1 (by decide)]
  simp [finishGroup]

theorem funcNamePiecesForPrint_plain (name : String) (left : '[' ∉ name.toList) :
    funcNamePiecesForPrint name = ⟨name, "", "", "", ""⟩ := by
  simp [funcNamePiecesForPrint, outsidePlain name.toList left]

theorem funcNamePiecesForPrint_one (head body tail : List Char)
    (headPlain : '[' ∉ head) (tailPlain : '[' ∉ tail) (balanced : Balanced body) :
    funcNamePiecesForPrint (String.ofList (head ++ '[' :: (body ++ ']' :: tail))) =
      ⟨String.ofList head, "[...]", String.ofList tail, "", ""⟩ := by
  simp [funcNamePiecesForPrint, outsideOpening head _ headPlain, outsidePlain tail tailPlain,
    finishOuter body tail balanced]

theorem funcNamePiecesForPrint_two (head first middle second tail : List Char)
    (headPlain : '[' ∉ head) (middlePlain : '[' ∉ middle)
    (firstBalanced : Balanced first) (secondBalanced : Balanced second) :
    funcNamePiecesForPrint
        (String.ofList (head ++ '[' :: (first ++ ']' :: (middle ++ '[' :: (second ++ ']' :: tail))))) =
      ⟨String.ofList head, "[...]", String.ofList middle, "[...]", String.ofList tail⟩ := by
  simp [funcNamePiecesForPrint, outsideOpening head _ headPlain, outsideOpening middle _ middlePlain,
    finishOuter first _ firstBalanced, finishOuter second _ secondBalanced]

end GoLean.Runtime.FunctionNamePieces
