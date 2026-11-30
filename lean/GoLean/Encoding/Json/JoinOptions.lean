import GoLean.Encoding.Json.ComposeOptions

namespace GoLean.Encoding.Json

/-- Go 1.27.0 encoding/json/v2/options.go:77–81. Public option joining
starts with a fresh, empty options structure. -/
def joinOptions (sources : List ComposeOptions.Source) : ComposeOptions.JoinResult :=
  ComposeOptions.join (some {}) sources

theorem joinOptions_empty :
    joinOptions [] = ⟨some {}, "ok"⟩ := rfl

theorem joinOptions_indentOverride (first last : List Nat) :
    (joinOptions [.indent first, .indent last]).state.map (fun opts => opts.indent) =
      some last := rfl

theorem joinOptions_preservesIndent (indent : List Nat) :
    (joinOptions [.indent indent, .bools 2048]).state.map
      (fun opts => opts.indent) = some indent := rfl

end GoLean.Encoding.Json
