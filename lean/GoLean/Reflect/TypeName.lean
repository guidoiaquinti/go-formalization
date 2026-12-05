import Init.Omega
import Init.Data.List.Scan.Lemmas
import GoLean.Runtime.FunctionName

namespace GoLean.Reflect.TypeName

open GoLean.Runtime.FunctionName (Balanced)

private def nextDepth (depth : Int) (c : Char) : Int :=
  if c = ']' then depth + 1
  else if c = '[' then depth - 1
  else depth

private def scan (depth : Int) : List Char → List Char
  | [] => []
  | c :: tail =>
    if c = '.' ∧ depth = 0 then []
    else c :: scan (nextDepth depth c) tail

/-- Go 1.27.0, src/reflect/type.go:725–742. Scan the display name
from right to left until a dot at zero square-bracket depth.
Characters preserve the source's ASCII delimiters in UTF-8 names. -/
def typeName : Bool → String → String
  | false, _ => ""
  | true, display => String.ofList ((scan 0 display.toList.reverse).reverse)

private def bracketDelta (c : Char) : Int :=
  if c = ']' then 1 else if c = '[' then -1 else 0

/-- Pair each character, running right to left, with the cumulative
bracket depth before reading that character. -/
def rightToLeftDepths (depth : Int) (characters : List Char) : List (Char × Int) :=
  characters.zip (characters.scanl (fun current c => current + bracketDelta c) depth)

def beforeNameBoundary (entry : Char × Int) : Bool :=
  decide (¬ (entry.1 = '.' ∧ entry.2 = 0))

private theorem nextDepth_accumulate (depth : Int) (c : Char) :
    nextDepth depth c = depth + bracketDelta c := by
  by_cases right : c = ']' <;> by_cases left : c = '[' <;>
    simp [nextDepth, bracketDelta, right, left, Int.sub_eq_add_neg]

private theorem scan_boundary (depth : Int) (characters : List Char) :
    scan depth characters =
      ((rightToLeftDepths depth characters).takeWhile beforeNameBoundary).map Prod.fst := by
  induction characters generalizing depth with
  | nil => rfl
  | cons c tail ih =>
    have step : rightToLeftDepths depth (c :: tail) =
        (c, depth) :: rightToLeftDepths (depth + bracketDelta c) tail := by
      simp [rightToLeftDepths, List.scanl_cons]
    rw [step]
    by_cases delimiter : c = '.' ∧ depth = 0
    · simp [scan, beforeNameBoundary, delimiter]
    · simp [scan, beforeNameBoundary, delimiter, ih, nextDepth_accumulate]

/-- Retain exactly the suffix before the first zero-depth dot scanned
from the right, with no assumption that the display brackets balance. -/
theorem typeName_boundary (display : String) :
    typeName true display = String.ofList
      (((rightToLeftDepths 0 display.toList.reverse).takeWhile beforeNameBoundary).map Prod.fst).reverse := by
  rw [typeName, scan_boundary]

theorem typeName_full_if_no_boundary (display : String)
    (none : ∀ entry ∈ rightToLeftDepths 0 display.toList.reverse, beforeNameBoundary entry) :
    typeName true display = display := by
  rw [typeName_boundary]
  have takeAll :
      (rightToLeftDepths 0 display.toList.reverse).takeWhile beforeNameBoundary =
        rightToLeftDepths 0 display.toList.reverse := by
    simpa using List.takeWhile_append_of_pos (l₂ := []) none
  rw [takeAll]
  unfold rightToLeftDepths
  rw [List.map_fst_zip (by simp), List.reverse_reverse, String.ofList_toList]

private theorem scanBare (bare rest : List Char)
    (dot : '.' ∉ bare) (left : '[' ∉ bare) (right : ']' ∉ bare) :
    scan 0 (bare ++ rest) = bare ++ scan 0 rest := by
  induction bare with
  | nil => rfl
  | cons c tail ih =>
    simp only [List.mem_cons, not_or] at dot left right
    have d := Ne.symm dot.1
    have l := Ne.symm left.1
    have r := Ne.symm right.1
    simp [scan, nextDepth, d, l, r, ih dot.2 left.2 right.2]

private theorem scanBalanced {text : List Char} (balanced : Balanced text)
    (depth : Int) (positive : 0 < depth) (rest : List Char) :
    scan depth (text.reverse ++ rest) = text.reverse ++ scan depth rest := by
  induction balanced generalizing depth rest with
  | empty => rfl
  | text c tail left right _ ih =>
    simp only [List.reverse_cons, List.append_assoc, List.cons_append, List.nil_append]
    rw [ih depth positive]
    have nonzero : depth ≠ 0 := by omega
    simp [scan, nextDepth, left, right, nonzero]
  | group body tail _ _ bodyIH tailIH =>
    simp only [List.reverse_cons, List.reverse_append, List.append_assoc, List.cons_append, List.nil_append]
    rw [tailIH depth positive]
    have opening (text : List Char) : scan depth (']' :: text) = ']' :: scan (depth + 1) text := by
      simp [scan, nextDepth]
    have closing (text : List Char) : scan (depth + 1) ('[' :: text) = '[' :: scan depth text := by
      simp [scan, nextDepth]
    rw [opening, bodyIH (depth + 1) (by omega), closing]

theorem typeName_unnamed (display : String) : typeName false display = "" := rfl

theorem typeName_unqualified (base : List Char)
    (dot : '.' ∉ base) (left : '[' ∉ base) (right : ']' ∉ base) :
    typeName true (String.ofList base) = String.ofList base := by
  simp only [typeName, String.toList_ofList]
  rw [← List.append_nil base.reverse, scanBare _ [] (by simpa) (by simpa) (by simpa)]
  simp [scan]

theorem typeName_qualified (pkg base : List Char)
    (dot : '.' ∉ base) (left : '[' ∉ base) (right : ']' ∉ base) :
    typeName true (String.ofList (pkg ++ '.' :: base)) = String.ofList base := by
  simp only [typeName, String.toList_ofList, List.reverse_append, List.reverse_cons,
    List.append_assoc, List.cons_append, List.nil_append]
  rw [scanBare base.reverse _ (by simpa) (by simpa) (by simpa)]
  simp [scan]

theorem typeName_balanced_generic (pkg base arguments : List Char)
    (dot : '.' ∉ base) (left : '[' ∉ base) (right : ']' ∉ base)
    (balanced : Balanced arguments) :
    typeName true (String.ofList (pkg ++ '.' :: base ++ '[' :: arguments ++ [']'])) =
      String.ofList (base ++ '[' :: arguments ++ [']']) := by
  simp only [typeName, String.toList_ofList, List.reverse_append, List.reverse_cons,
    List.reverse_nil, List.append_assoc, List.cons_append, List.nil_append]
  have opening (text : List Char) : scan 0 (']' :: text) = ']' :: scan 1 text := by
    simp [scan, nextDepth]
  have closing (text : List Char) : scan 1 ('[' :: text) = '[' :: scan 0 text := by
    simp [scan, nextDepth]
  rw [opening, scanBalanced balanced 1 (by decide), closing,
    scanBare base.reverse _ (by simpa) (by simpa) (by simpa)]
  simp [scan, List.reverse_append, List.reverse_cons, List.append_assoc]

theorem typeName_unbalanced_tag :
    typeName true "pkg.Box[struct { X int \"[\" }]" =
      "pkg.Box[struct { X int \"[\" }]" := by decide

end GoLean.Reflect.TypeName
