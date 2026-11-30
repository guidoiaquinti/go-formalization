namespace GoLean.Html.Template

/-- Go 1.27.0 html/template/template.go:403–437. The parser callback supplies
the effects of allocating, associating, and parsing the selected template.
Its state is retained on error so callers can inspect partial changes. -/
def parseFiles (check : Option String → Except ε Unit) (emptyError : ε)
    (readFile : String → Except ε (String × String))
    (parse : σ → String → String → String → σ × Except ε Unit)
    (root : Option String) (state : σ) (files : List String) :
    σ × Except ε (Option String) :=
  match check root with
  | .error err => (state, .error err)
  | .ok () =>
    if files.isEmpty then (state, .error emptyError)
    else go root state files
where
  go (root : Option String) (state : σ) : List String → σ × Except ε (Option String)
    | [] => (state, .ok root)
    | file :: rest =>
      match readFile file with
      | .error err => (state, .error err)
      | .ok (name, text) =>
        let rootName := root.getD name
        let (state, result) := parse state rootName name text
        match result with
        | .error err => (state, .error err)
        | .ok () => go (some rootName) state rest

/-- Go 1.27.0 html/template/template.go:397–399. The method supplies the
OS reader and forwards the receiver and ordered filenames. -/
def templateParseFiles (check : Option String → Except ε Unit) (emptyError : ε)
    (readOS : String → Except ε (String × String))
    (parse : σ → String → String → String → σ × Except ε Unit)
    (root : Option String) (state : σ) (files : List String) :
    σ × Except ε (Option String) :=
  parseFiles check emptyError readOS parse root state files

/-- Go 1.27.0 html/template/template.go:385–387. The package function
passes no root template and uses the OS reader. -/
def packageParseFiles (check : Option String → Except ε Unit) (emptyError : ε)
    (readOS : String → Except ε (String × String))
    (parse : σ → String → String → String → σ × Except ε Unit)
    (state : σ) (files : List String) : σ × Except ε (Option String) :=
  parseFiles check emptyError readOS parse none state files

theorem parseFiles_checkError (check : Option String → Except ε Unit) (emptyError : ε)
    (readFile : String → Except ε (String × String))
    (parse : σ → String → String → String → σ × Except ε Unit)
    (root : Option String) (state : σ) (files : List String) (err : ε)
    (failed : check root = .error err) :
    parseFiles check emptyError readFile parse root state files = (state, .error err) := by
  simp [parseFiles, failed]

theorem parseFiles_parseError (check : Option String → Except ε Unit) (emptyError : ε)
    (readFile : String → Except ε (String × String))
    (parse : σ → String → String → String → σ × Except ε Unit)
    (root : Option String) (state changed : σ) (file name text : String) (rest : List String)
    (err : ε) (checked : check root = .ok ()) (read : readFile file = .ok (name, text))
    (failed : parse state (root.getD name) name text = (changed, .error err)) :
    parseFiles check emptyError readFile parse root state (file :: rest) =
      (changed, .error err) := by
  simp [parseFiles, checked, parseFiles.go, read, failed]

theorem parseFiles_firstName (check : Option String → Except ε Unit) (emptyError : ε)
    (readFile : String → Except ε (String × String))
    (parse : σ → String → String → String → σ × Except ε Unit)
    (state changed : σ) (file name text : String)
    (checked : check none = .ok ()) (read : readFile file = .ok (name, text))
    (parsed : parse state name name text = (changed, .ok ())) :
    parseFiles check emptyError readFile parse none state [file] =
      (changed, .ok (some name)) := by
  simp [parseFiles, checked, parseFiles.go, read, parsed]

theorem templateParseFiles_delegates (check : Option String → Except ε Unit)
    (emptyError : ε) (readOS : String → Except ε (String × String))
    (parse : σ → String → String → String → σ × Except ε Unit)
    (root : Option String) (state : σ) (files : List String) :
    templateParseFiles check emptyError readOS parse root state files =
      parseFiles check emptyError readOS parse root state files := rfl

theorem packageParseFiles_delegates (check : Option String → Except ε Unit)
    (emptyError : ε) (readOS : String → Except ε (String × String))
    (parse : σ → String → String → String → σ × Except ε Unit)
    (state : σ) (files : List String) :
    packageParseFiles check emptyError readOS parse state files =
      parseFiles check emptyError readOS parse none state files := rfl

end GoLean.Html.Template
