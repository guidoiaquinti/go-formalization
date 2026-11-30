namespace GoLean.Encoding.Json

/-- Go 1.27.0 encoding/json/v2_indent.go:83–131. The formatting result
already includes prefix and indentation substitution. Trailing JSON
whitespace from the source is appended only after successful formatting. -/
def indent (dst source : List Nat) (formatted : Except ε (List Nat)) :
    List Nat × Except ε Unit :=
  match formatted with
  | .error err => (dst, .error err)
  | .ok bytes =>
    let trailing := (source.reverse.takeWhile ([32, 10, 13, 9].contains ·)).reverse
    (dst ++ bytes ++ trailing, .ok ())

theorem indent_preservesOnError (dst source : List Nat) (err : ε) :
    indent dst source (.error err) = (dst, .error err) := rfl

theorem indent_legacyTrailing (dst body : List Nat) :
    indent (ε := ε) dst [32, 110, 117, 108, 108, 9, 13, 10] (.ok body) =
      (dst ++ body ++ [9, 13, 10], .ok ()) := rfl

end GoLean.Encoding.Json
