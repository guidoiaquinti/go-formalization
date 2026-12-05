import Init.Omega

namespace GoLean.Runtime.FunctionPackagePath

/-- Go 1.27.0, runtime/symtab.go:1152–1166. The input is the name
after funcNameForPrint. Scan back to the last slash, then forward
to the first dot. The absent result marks the fatal bounds failure for an empty name. -/
def funcpkgpath (name : List Nat) : Option (List Nat) :=
  if name.isEmpty then none else
    let suffixLength := (name.reverse.takeWhile (· != 47)).length
    let start := name.length - (suffixLength + 1)
    some (name.take start ++ (name.drop start).takeWhile (· != 46))

theorem funcpkgpath_empty : funcpkgpath [] = none := rfl

theorem funcpkgpath_no_slash (name : List Nat) (nonempty : name ≠ [])
    (plain : ∀ b ∈ name, (b != 47) = true) :
    funcpkgpath name = some (name.takeWhile (· != 46)) := by
  have reversed : ∀ b ∈ name.reverse, (b != 47) = true := by simpa using plain
  have scan : name.reverse.takeWhile (· != 47) = name.reverse := by
    simpa using List.takeWhile_append_of_pos (l₂ := []) reversed
  simp [funcpkgpath, nonempty, scan]

theorem funcpkgpath_last_slash (head tail : List Nat)
    (plain : ∀ b ∈ tail, (b != 47) = true) :
    funcpkgpath (head ++ 47 :: tail) =
      some (head ++ 47 :: tail.takeWhile (· != 46)) := by
  have reversed : ∀ b ∈ tail.reverse, (b != 47) = true := by simpa using plain
  have scan : ((head ++ 47 :: tail).reverse.takeWhile (· != 47)).length = tail.length := by
    simp [List.reverse_append, List.reverse_cons, List.append_assoc,
      List.takeWhile_append_of_pos reversed]
  have start : (head ++ 47 :: tail).length - (tail.length + 1) = head.length := by
    simp
  have nonempty : (head ++ 47 :: tail).isEmpty = false := by simp
  simp only [funcpkgpath, nonempty, Bool.false_eq_true, ite_false, scan, start,
    List.take_left, List.drop_left] <;> rfl

end GoLean.Runtime.FunctionPackagePath
