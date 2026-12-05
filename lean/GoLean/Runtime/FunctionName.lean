namespace GoLean.Runtime.FunctionName

/-- Process balanced outer bracket groups, preserving text at depth zero. -/
private def formatName (depth : Nat) : List Char → List Char
  | [] => []
  | c :: tail =>
    if c == '[' then
      if depth == 0 then "[...]".toList ++ formatName 1 tail
      else formatName (depth + 1) tail
    else if c == ']' then formatName (depth - 1) tail
    else if depth == 0 then c :: formatName 0 tail
    else formatName depth tail

/-- Valid compiler-style names with at most two outer bracket groups.
Go 1.27.0 runtime/traceback.go:747–821. Nonbalanced names are outside scope. -/
def funcNameForPrint (name : String) : String :=
  String.ofList (formatName 0 name.toList)

private theorem plainText (text : List Char) (left : '[' ∉ text) (right : ']' ∉ text) :
    formatName 0 text = text := by
  induction text with
  | nil => rfl
  | cons c tail ih =>
    simp only [List.mem_cons, not_or] at left right
    have l : c ≠ '[' := Ne.symm left.1
    have r : c ≠ ']' := Ne.symm right.1
    simp [formatName, l, r, ih left.2 right.2]

theorem funcNameForPrint_plain (name : String) (left : '[' ∉ name.toList)
    (right : ']' ∉ name.toList) : funcNameForPrint name = name := by
  simp [funcNameForPrint, plainText name.toList left right]

private theorem insidePlain (part rest : List Char) (left : '[' ∉ part) (right : ']' ∉ part) :
    formatName 1 (part ++ ']' :: rest) = formatName 0 rest := by
  induction part with
  | nil => simp [formatName]
  | cons c tail ih =>
    simp only [List.mem_cons, not_or] at left right
    have l : c ≠ '[' := Ne.symm left.1
    have r : c ≠ ']' := Ne.symm right.1
    simp [formatName, l, r, ih left.2 right.2]

theorem funcNameForPrint_group (part rest : List Char) (left : '[' ∉ part)
    (right : ']' ∉ part) :
    funcNameForPrint (String.ofList ('[' :: (part ++ ']' :: rest))) =
      String.ofList ("[...]".toList ++ formatName 0 rest) := by
  simp [funcNameForPrint, formatName, insidePlain part rest left right]

/-- Contents of a shape group: ordinary characters interspersed with balanced
nested bracket groups. -/
inductive Balanced : List Char → Prop where
  | empty : Balanced []
  | text (c : Char) (tail : List Char) (left : c ≠ '[') (right : c ≠ ']') :
      Balanced tail → Balanced (c :: tail)
  | group (body tail : List Char) :
      Balanced body → Balanced tail → Balanced ('[' :: (body ++ ']' :: tail))

private theorem insideBalanced {part : List Char} (balanced : Balanced part)
    (depth : Nat) (positive : 0 < depth) (rest : List Char) :
    formatName depth (part ++ rest) = formatName depth rest := by
  induction balanced generalizing depth rest with
  | empty => rfl
  | text c tail left right _ ih =>
    simpa [formatName, left, right, Nat.ne_of_gt positive] using ih depth positive rest
  | group body tail _ _ bodyIH tailIH =>
    calc
      formatName depth (('[' :: (body ++ ']' :: tail)) ++ rest) =
          formatName (depth + 1) (body ++ ']' :: (tail ++ rest)) := by
        simp [formatName, Nat.ne_of_gt positive, List.append_assoc]
      _ = formatName (depth + 1) (']' :: (tail ++ rest)) :=
        bodyIH (depth + 1) (Nat.zero_lt_succ depth) _
      _ = formatName depth (tail ++ rest) := by simp [formatName]
      _ = formatName depth rest := tailIH depth positive rest

private theorem formatGroup (body rest : List Char) (balanced : Balanced body) :
    formatName 0 ('[' :: (body ++ ']' :: rest)) =
      "[...]".toList ++ formatName 0 rest := by
  have inside := insideBalanced balanced 1 (by decide) (']' :: rest)
  simp [formatName, inside]

private theorem plainAppend (text rest : List Char) (left : '[' ∉ text) (right : ']' ∉ text) :
    formatName 0 (text ++ rest) = text ++ formatName 0 rest := by
  induction text with
  | nil => rfl
  | cons c tail ih =>
    simp only [List.mem_cons, not_or] at left right
    have l : c ≠ '[' := Ne.symm left.1
    have r : c ≠ ']' := Ne.symm right.1
    simp [formatName, l, r, ih left.2 right.2]

theorem funcNameForPrint_nested_group (head body tail : List Char) (balanced : Balanced body)
    (headLeft : '[' ∉ head) (headRight : ']' ∉ head)
    (tailLeft : '[' ∉ tail) (tailRight : ']' ∉ tail) :
    funcNameForPrint (String.ofList (head ++ '[' :: (body ++ ']' :: tail))) =
      String.ofList (head ++ "[...]".toList ++ tail) := by
  simp only [funcNameForPrint, String.toList_ofList]
  rw [plainAppend head _ headLeft headRight, formatGroup body tail balanced,
    plainText tail tailLeft tailRight]
  simp [List.append_assoc]

theorem funcNameForPrint_two_groups (head first middle second tail : List Char)
    (firstBalanced : Balanced first) (secondBalanced : Balanced second)
    (headLeft : '[' ∉ head) (headRight : ']' ∉ head)
    (middleLeft : '[' ∉ middle) (middleRight : ']' ∉ middle)
    (tailLeft : '[' ∉ tail) (tailRight : ']' ∉ tail) :
    funcNameForPrint
      (String.ofList (head ++ '[' :: (first ++ ']' :: (middle ++ '[' :: (second ++ ']' :: tail))))) =
      String.ofList (head ++ "[...]".toList ++ middle ++ "[...]".toList ++ tail) := by
  simp only [funcNameForPrint, String.toList_ofList]
  rw [plainAppend head _ headLeft headRight, formatGroup first _ firstBalanced,
    plainAppend middle _ middleLeft middleRight, formatGroup second tail secondBalanced,
    plainText tail tailLeft tailRight]
  simp [List.append_assoc]

end GoLean.Runtime.FunctionName
