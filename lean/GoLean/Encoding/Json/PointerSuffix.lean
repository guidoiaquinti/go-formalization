namespace GoLean.Encoding.Json

/-- The suffix is empty or begins with a slash. Slashes within names are escaped.
https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/errors.go#L203-L213 -/
def appendPointerSuffix (base reversed : List Nat) : List Nat :=
  base ++ ((reversed.splitOn 47).drop 1).reverse.flatMap (47 :: ·)

theorem appendPointerSuffix_retainsBase (base reversed : List Nat) :
    (appendPointerSuffix base reversed).take base.length = base := by
  simp [appendPointerSuffix]

theorem appendPointerSuffix_reversesTokens (base : List Nat) :
    appendPointerSuffix base [47, 98, 98, 47, 97] = base ++ [47, 97, 47, 98, 98] := rfl

end GoLean.Encoding.Json
