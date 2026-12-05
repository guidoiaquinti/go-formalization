import GoLean.Runtime.FunctionNamePieces

namespace GoLean.Runtime.PrintFunctionName

open GoLean.Runtime.FunctionNamePieces
open GoLean.Runtime.FunctionName (Balanced)

/-- User-visible output of Go 1.27.0 runtime.printFuncName. -/
def printFuncName (name : String) : String :=
  if name == "runtime.gopanic" then "panic"
  else
    let p := funcNamePiecesForPrint name
    p.first ++ p.second ++ p.third ++ p.fourth ++ p.fifth

theorem printFuncName_panic : printFuncName "runtime.gopanic" = "panic" := rfl

theorem printFuncName_plain (name : String) (ordinary : name ≠ "runtime.gopanic")
    (plain : '[' ∉ name.toList) : printFuncName name = name := by
  simp [printFuncName, ordinary, funcNamePiecesForPrint_plain name plain]

theorem printFuncName_one (head body tail : List Char)
    (headPlain : '[' ∉ head) (tailPlain : '[' ∉ tail) (balanced : Balanced body)
    (ordinary : String.ofList (head ++ '[' :: (body ++ ']' :: tail)) ≠ "runtime.gopanic") :
    printFuncName (String.ofList (head ++ '[' :: (body ++ ']' :: tail))) =
      String.ofList head ++ "[...]" ++ String.ofList tail := by
  simp only [printFuncName, beq_iff_eq, ite_eq_right ordinary]
  rw [funcNamePiecesForPrint_one head body tail headPlain tailPlain balanced]
  simp [String.append_assoc]

theorem printFuncName_two (head first middle second tail : List Char)
    (headPlain : '[' ∉ head) (middlePlain : '[' ∉ middle)
    (firstBalanced : Balanced first) (secondBalanced : Balanced second)
    (ordinary : String.ofList (head ++ '[' :: (first ++ ']' :: (middle ++ '[' :: (second ++ ']' :: tail)))) ≠
      "runtime.gopanic") :
    printFuncName (String.ofList (head ++ '[' :: (first ++ ']' :: (middle ++ '[' :: (second ++ ']' :: tail))))) =
      String.ofList head ++ "[...]" ++ String.ofList middle ++ "[...]" ++ String.ofList tail := by
  simp only [printFuncName, beq_iff_eq, ite_eq_right ordinary]
  rw [funcNamePiecesForPrint_two head first middle second tail
    headPlain middlePlain firstBalanced secondBalanced]

end GoLean.Runtime.PrintFunctionName
