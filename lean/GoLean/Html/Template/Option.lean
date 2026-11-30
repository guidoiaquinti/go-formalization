namespace GoLean.Html.Template

inductive MissingKey where
  | invalid
  | zero
  | error
  deriving Repr, BEq

-- The result retains each successful change before a panic.
-- https://github.com/golang/go/blob/go1.27.0/src/html/template/template.go#L77-L80
-- https://github.com/golang/go/blob/go1.27.0/src/text/template/option.go#L41-L69
def templateOption (state : MissingKey) : List String → MissingKey × Option String
  | [] => (state, none)
  | opt :: rest =>
    if opt == "" then (state, some "empty option string")
    else if opt == "missingkey=default" || opt == "missingkey=invalid" then templateOption .invalid rest
    else if opt == "missingkey=zero" then templateOption .zero rest
    else if opt == "missingkey=error" then templateOption .error rest
    else (state, some ("unrecognized option: " ++ opt))

theorem templateOption_empty (state : MissingKey) : templateOption state [] = (state, none) := rfl

theorem templateOption_stops (state : MissingKey) (rest : List String) :
    templateOption state ("" :: rest) = (state, some "empty option string") := rfl

theorem templateOption_partial (state : MissingKey) (rest : List String) :
    templateOption state ("missingkey=zero" :: "" :: rest) =
      (.zero, some "empty option string") := rfl

end GoLean.Html.Template
