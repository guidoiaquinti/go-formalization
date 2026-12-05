import GoLean.Strings.TrimSpace

namespace GoLean.Go.Build.Constraint

private def marker : List (BitVec 8) := [43, 98, 117, 105, 108, 100]

/-- Go 1.27.0 go/build/constraint/expr.go:360–397. The comment marker
must start at byte zero. Whitespace between it and the directive is optional. -/
def splitPlusBuild (input : List (BitVec 8)) : Option (List (BitVec 8)) :=
  let line := if input.getLast? == some 10 then input.dropLast else input
  if line.contains 10 || !([47, 47] : List (BitVec 8)).isPrefixOf line then none
  else
    let comment := GoLean.Strings.trimSpace (line.drop 2)
    if !marker.isPrefixOf comment then none
    else
      let suffix := comment.drop marker.length
      let trimmed := GoLean.Strings.trimSpace suffix
      if suffix.length == trimmed.length && !suffix.isEmpty then none else some trimmed

def isPlusBuild (input : List (BitVec 8)) : Bool := (splitPlusBuild input).isSome

theorem isPlusBuild_bare : isPlusBuild ([47, 47] ++ marker) = true := by decide

theorem isPlusBuild_doubleLF : isPlusBuild ([47, 47] ++ marker ++ [10, 10]) = false := by decide

theorem splitPlusBuild_bare : splitPlusBuild ([47, 47] ++ marker) = some [] := rfl

theorem splitPlusBuild_separators :
    splitPlusBuild ([47, 47, 9] ++ marker ++ [32, 108, 13, 10]) = some [108] := rfl

theorem isPlusBuild_withoutSpaceAfterComment :
    isPlusBuild ([47, 47] ++ marker ++ [32, 120]) = true := by decide

theorem splitPlusBuild_preservesInternalWhitespace :
    splitPlusBuild ([47, 47] ++ marker ++ [32, 97, 9, 32, 98, 13, 10]) =
      some [97, 9, 32, 98] := rfl

end GoLean.Go.Build.Constraint
