import GoLean.Encoding.Json.ComposeOptions

namespace GoLean.Encoding.Json

/-- Go 1.27.0 encoding/json/v2/options.go:95–97. The setter supplies the
query selected by the zero value of its Go argument type. -/
def getPublicOption (opts : ComposeOptions.Source) (zero : α)
    (setter : α → Except String ComposeOptions.Query) : ComposeOptions.QueryResult :=
  ComposeOptions.getOption opts (setter zero)

theorem getPublicOption_delegates (opts : ComposeOptions.Source) (zero : α)
    (setter : α → Except String ComposeOptions.Query) :
    getPublicOption opts zero setter = ComposeOptions.getOption opts (setter zero) := rfl

theorem getPublicOption_failedSetter (zero : α) (err : String) :
    getPublicOption .missing zero (fun _ => .error err) = ⟨true, .error err⟩ := rfl

end GoLean.Encoding.Json
