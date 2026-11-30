namespace GoLean.Html.Template

structure FuncEntry where
  name : String
  value : Nat
  validName : Bool
  resultCount : Option Nat
  secondIsError : Bool

inductive FuncError where
  | name
  | value
  | resultCount
  | secondResult

private def validate (entry : FuncEntry) : Option FuncError :=
  if !entry.validName then some .name
  else match entry.resultCount with
  | none => some .value
  | some 1 => none
  | some 2 => if entry.secondIsError then none else some .secondResult
  | some _ => some .resultCount

abbrev FuncTable := List (String × Nat)

private def addExec : FuncTable → List FuncEntry → FuncTable × Option FuncError
  | table, [] => (table, none)
  | table, entry :: rest =>
    match validate entry with
    | some err => (table, some err)
    | none => addExec ((entry.name, entry.value) :: table) rest

-- Input entries follow one map iteration order. Lookup uses the first binding.
-- https://github.com/golang/go/blob/go1.27.0/src/html/template/template.go#L334-L344
-- https://github.com/golang/go/blob/go1.27.0/src/text/template/template.go#L177-L184
-- https://github.com/golang/go/blob/go1.27.0/src/text/template/funcs.go#L72-L123
def templateFuncs (exec parse : FuncTable) (entries : List FuncEntry) :
    FuncTable × FuncTable × Option FuncError :=
  let (exec, err) := addExec exec entries
  match err with
  | some _ => (exec, parse, err)
  | none => (exec, entries.map (fun entry => (entry.name, entry.value)) ++ parse, none)

theorem templateFuncs_parseUnchangedOnError (exec parse : FuncTable) (entries : List FuncEntry)
    (h : (templateFuncs exec parse entries).2.2.isSome) :
    (templateFuncs exec parse entries).2.1 = parse := by
  cases he : addExec exec entries with
  | mk next err =>
    cases err <;> simp_all [templateFuncs]

end GoLean.Html.Template
