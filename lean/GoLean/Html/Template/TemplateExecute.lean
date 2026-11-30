namespace GoLean.Html.Template

/-- Go 1.27.0 html/template/template.go:121–126. Escape effects are
retained on error; a successful escape passes the writer and data to execution. -/
def templateExecute (escape : σ → σ × Except ε Unit)
    (execute : σ → ω → α → σ × ω × Except ε Unit)
    (state : σ) (writer : ω) (data : α) : σ × ω × Except ε Unit :=
  match escape state with
  | (next, .error err) => (next, writer, .error err)
  | (next, .ok ()) => execute next writer data

/-- Go 1.27.0 html/template/template.go:135–141. Lookup supplies the
associated template and any state changes made while escaping it. -/
def templateExecuteTemplate (lookup : σ → String → σ × Except ε τ)
    (execute : σ → τ → ω → α → σ × ω × Except ε Unit)
    (state : σ) (writer : ω) (name : String) (data : α) : σ × ω × Except ε Unit :=
  match lookup state name with
  | (next, .error err) => (next, writer, .error err)
  | (next, .ok target) => execute next target writer data

theorem templateExecute_escapeError (escape : σ → σ × Except ε Unit)
    (execute : σ → ω → α → σ × ω × Except ε Unit)
    (state next : σ) (writer : ω) (data : α) (err : ε)
    (failed : escape state = (next, .error err)) :
    templateExecute escape execute state writer data = (next, writer, .error err) := by
  simp [templateExecute, failed]

theorem templateExecute_forwards (escape : σ → σ × Except ε Unit)
    (execute : σ → ω → α → σ × ω × Except ε Unit)
    (state next : σ) (writer : ω) (data : α)
    (escaped : escape state = (next, .ok ())) :
    templateExecute escape execute state writer data = execute next writer data := by
  simp [templateExecute, escaped]

theorem templateExecuteTemplate_lookupError (lookup : σ → String → σ × Except ε τ)
    (execute : σ → τ → ω → α → σ × ω × Except ε Unit)
    (state next : σ) (writer : ω) (name : String) (data : α) (err : ε)
    (failed : lookup state name = (next, .error err)) :
    templateExecuteTemplate lookup execute state writer name data = (next, writer, .error err) := by
  simp [templateExecuteTemplate, failed]

theorem templateExecuteTemplate_forwards (lookup : σ → String → σ × Except ε τ)
    (execute : σ → τ → ω → α → σ × ω × Except ε Unit)
    (state next : σ) (writer : ω) (name : String) (data : α) (target : τ)
    (found : lookup state name = (next, .ok target)) :
    templateExecuteTemplate lookup execute state writer name data =
      execute next target writer data := by
  simp [templateExecuteTemplate, found]

end GoLean.Html.Template
