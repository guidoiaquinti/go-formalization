namespace GoLean.Html.Template

/-- Go 1.27.0 html/template/template.go:506–520. Match lists are appended in
pattern order. The globber, no-match error formatter, and parser are inputs. -/
def parseFS (glob : String → Except ε (List String)) (noMatches : String → ε)
    (parse : List String → Except ε α) (patterns : List String) : Except ε α := do
  let names ← patterns.foldlM (fun collected pattern => do
    let files ← glob pattern
    if files.isEmpty then throw (noMatches pattern)
    else pure (collected ++ files)) []
  parse names

/-- Go 1.27.0 html/template/template.go:502–504. The variadic method
passes its receiver, filesystem, and pattern list to the shared helper. -/
def templateParseFS (receiver : ρ) (fs : σ)
    (glob : σ → String → Except ε (List String)) (noMatches : String → ε)
    (parse : ρ → σ → List String → Except ε α) (patterns : List String) : Except ε α :=
  parseFS (glob fs) noMatches (parse receiver fs) patterns

/-- Go 1.27.0 html/template/template.go:494–496. The package function
uses a nil receiver and forwards the filesystem and patterns. -/
def packageParseFS (fs : σ)
    (glob : σ → String → Except ε (List String)) (noMatches : String → ε)
    (parse : Option ρ → σ → List String → Except ε α) (patterns : List String) : Except ε α :=
  templateParseFS none fs glob noMatches parse patterns

theorem parseFS_empty (glob : String → Except ε (List String))
    (noMatches : String → ε) (parse : List String → Except ε α) :
    parseFS glob noMatches parse [] = parse [] := rfl

theorem parseFS_firstError (glob : String → Except ε (List String))
    (noMatches : String → ε) (parse : List String → Except ε α)
    (pattern : String) (rest : List String) (err : ε) (failed : glob pattern = .error err) :
    parseFS glob noMatches parse (pattern :: rest) = .error err := by
  unfold parseFS
  rw [List.foldlM_cons, failed]
  rfl

theorem parseFS_firstEmpty (glob : String → Except ε (List String))
    (noMatches : String → ε) (parse : List String → Except ε α)
    (pattern : String) (rest : List String) (empty : glob pattern = .ok []) :
    parseFS glob noMatches parse (pattern :: rest) = .error (noMatches pattern) := by
  unfold parseFS
  rw [List.foldlM_cons, empty]
  rfl

theorem parseFS_twoPatterns (glob : String → Except ε (List String))
    (noMatches : String → ε) (parse : List String → Except ε α)
    (a b x y : String) (xs ys : List String)
    (left : glob a = .ok (x :: xs)) (right : glob b = .ok (y :: ys)) :
    parseFS glob noMatches parse [a, b] = parse ((x :: xs) ++ (y :: ys)) := by
  unfold parseFS
  simp only [List.foldlM_cons, List.foldlM_nil, left, right]
  rfl

theorem templateParseFS_delegates (receiver : ρ) (fs : σ)
    (glob : σ → String → Except ε (List String)) (noMatches : String → ε)
    (parse : ρ → σ → List String → Except ε α) (patterns : List String) :
    templateParseFS receiver fs glob noMatches parse patterns =
      parseFS (glob fs) noMatches (parse receiver fs) patterns := rfl

theorem packageParseFS_delegates (fs : σ)
    (glob : σ → String → Except ε (List String)) (noMatches : String → ε)
    (parse : Option ρ → σ → List String → Except ε α) (patterns : List String) :
    packageParseFS fs glob noMatches parse patterns =
      parseFS (glob fs) noMatches (parse none fs) patterns := rfl

end GoLean.Html.Template
