namespace GoLean.Html.Template

/-- Go 1.27.0 html/template/template.go:469–481. Globbing and parsing are
supplied as callbacks so that path matching and file I/O stay outside the model. -/
def parseGlob (check : Except ε Unit) (glob : String → Except ε (List String))
    (noMatches : String → ε) (parse : List String → Except ε α)
    (pattern : String) : Except ε α := do
  check
  let names ← glob pattern
  if names.isEmpty then throw (noMatches pattern)
  else parse names

/-- Go 1.27.0 html/template/template.go:464–466. The receiver is
passed unchanged to the delegated parser and its parseability check. -/
def templateParseGlob (receiver : ρ) (check : ρ → Except ε Unit)
    (glob : String → Except ε (List String)) (noMatches : String → ε)
    (parse : ρ → List String → Except ε α) (pattern : String) : Except ε α :=
  parseGlob (check receiver) glob noMatches (parse receiver) pattern

/-- Go 1.27.0 html/template/template.go:450–452. Passing nil to
parseGlob permits parsing and lets the parser allocate the root template. -/
def packageParseGlob (glob : String → Except ε (List String))
    (noMatches : String → ε) (parse : Option ρ → List String → Except ε α)
    (pattern : String) : Except ε α :=
  parseGlob (.ok ()) glob noMatches (parse none) pattern

theorem parseGlob_checkError (err : ε) (glob : String → Except ε (List String))
    (noMatches : String → ε) (parse : List String → Except ε α) (pattern : String) :
    parseGlob (.error err) glob noMatches parse pattern = .error err := rfl

theorem parseGlob_globError (err : ε) (noMatches : String → ε)
    (parse : List String → Except ε α) (pattern : String) :
    parseGlob (.ok ()) (fun _ => .error err) noMatches parse pattern = .error err := rfl

theorem parseGlob_noMatches (noMatches : String → ε)
    (parse : List String → Except ε α) (pattern : String) :
    parseGlob (.ok ()) (fun _ => .ok []) noMatches parse pattern =
      .error (noMatches pattern) := rfl

theorem parseGlob_passMatches (first : String) (rest : List String)
    (noMatches : String → ε) (parse : List String → Except ε α) (pattern : String) :
    parseGlob (.ok ()) (fun _ => .ok (first :: rest)) noMatches parse pattern =
      parse (first :: rest) := rfl

theorem templateParseGlob_checkError (receiver : ρ) (check : ρ → Except ε Unit)
    (glob : String → Except ε (List String)) (noMatches : String → ε)
    (parse : ρ → List String → Except ε α) (pattern : String) (err : ε)
    (blocked : check receiver = .error err) :
    templateParseGlob receiver check glob noMatches parse pattern = .error err := by
  simp [templateParseGlob, blocked, parseGlob_checkError]

theorem templateParseGlob_passMatches (receiver : ρ) (check : ρ → Except ε Unit)
    (glob : String → Except ε (List String)) (noMatches : String → ε)
    (parse : ρ → List String → Except ε α) (pattern first : String) (rest : List String)
    (checked : check receiver = .ok ()) (matched : glob pattern = .ok (first :: rest)) :
    templateParseGlob receiver check glob noMatches parse pattern =
      parse receiver (first :: rest) := by
  rw [templateParseGlob, checked, parseGlob, matched] <;> rfl

theorem packageParseGlob_globError (noMatches : String → ε)
    (parse : Option ρ → List String → Except ε α) (pattern : String) (err : ε) :
    packageParseGlob (fun _ => .error err) noMatches parse pattern = .error err := rfl

theorem packageParseGlob_noMatches (noMatches : String → ε)
    (parse : Option ρ → List String → Except ε α) (pattern : String) :
    packageParseGlob (fun _ => .ok []) noMatches parse pattern =
      .error (noMatches pattern) := rfl

theorem packageParseGlob_passMatches (glob : String → Except ε (List String))
    (noMatches : String → ε) (parse : Option ρ → List String → Except ε α)
    (pattern first : String) (rest : List String)
    (matched : glob pattern = .ok (first :: rest)) :
    packageParseGlob glob noMatches parse pattern = parse none (first :: rest) := by
  rw [packageParseGlob, parseGlob, matched] <;> rfl

end GoLean.Html.Template
