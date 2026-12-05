import GoLean.Strings.TrimSpace

namespace GoLean.Go.Build.Constraint

private def directive : List (BitVec 8) :=
  [47, 47, 103, 111, 58, 98, 117, 105, 108, 100]

/-- Go 1.27.0 go/build/constraint/expr.go:165–198. Only one final LF
may be removed before checking for additional lines. -/
def splitGoBuild (input : List (BitVec 8)) : Option (List (BitVec 8)) :=
  let line := if input.getLast? == some 10 then input.dropLast else input
  if line.contains 10 || !(directive.isPrefixOf line) then none
  else
    let suffix := (GoLean.Strings.trimSpace line).drop directive.length
    let trimmed := GoLean.Strings.trimSpace suffix
    if suffix.length == trimmed.length && !suffix.isEmpty then none else some trimmed

def isGoBuild (input : List (BitVec 8)) : Bool := (splitGoBuild input).isSome

theorem isGoBuild_bare : isGoBuild directive = true := by decide

theorem isGoBuild_doubleLF : isGoBuild (directive ++ [10, 10]) = false := by decide

theorem splitGoBuild_bare : splitGoBuild directive = some [] := rfl

theorem splitGoBuild_separators :
    splitGoBuild (directive ++ [9, 108, 32, 13, 10]) = some [108] := rfl

theorem isGoBuild_requiresByteZero :
    isGoBuild ([32] ++ directive ++ [32, 120]) = false := by decide

theorem splitGoBuild_preservesMalformedPayload :
    splitGoBuild (directive ++ [32, 255, 33, 0]) = some [255, 33, 0] := rfl

end GoLean.Go.Build.Constraint
