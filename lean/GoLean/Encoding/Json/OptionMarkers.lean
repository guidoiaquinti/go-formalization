namespace GoLean.Encoding.Json.OptionMarkers

/-- Go 1.27.0 encoding/json/internal/jsonopts/options.go:68 and 214–217.
The marker methods return normally without reading or changing the receiver. -/
def structJSONOptions (_state : Option Nat) : Unit := ()
def byteLimitJSONOptions (_value : BitVec 64) : Unit := ()
def depthLimitJSONOptions (_value : Int) : Unit := ()
def indentJSONOptions (_value : List Nat) : Unit := ()
def indentPrefixJSONOptions (_value : List Nat) : Unit := ()

inductive FormatTagOption where
  | enabled
  | disabled
  deriving DecidableEq

/-- Go 1.27.0 encoding/json/internal/jsonopts/options_format.go:118–124.
These constructors project the two distinct static object identities. -/
def experimentalSupportFormatTag (enable : Bool) : FormatTagOption :=
  if enable then .enabled else .disabled

/-- Go 1.27.0 encoding/json/internal/jsonopts/options_format.go:28–30. -/
def supportFormatTag (receiver : Option FormatTagOption) : Option Bool :=
  receiver.map (· == .enabled)

theorem structJSONOptions_nil : structJSONOptions none = () := rfl

theorem byteLimitJSONOptions_inert (value : BitVec 64) : byteLimitJSONOptions value = () := rfl

theorem depthLimitJSONOptions_inert (value : Int) : depthLimitJSONOptions value = () := rfl

theorem indentJSONOptions_inert (value : List Nat) : indentJSONOptions value = () := rfl

theorem indentPrefixJSONOptions_inert (value : List Nat) : indentPrefixJSONOptions value = () := rfl

theorem experimentalSupportFormatTag_distinct :
    experimentalSupportFormatTag true ≠ experimentalSupportFormatTag false := by decide

theorem supportFormatTag_value (enabled : Bool) :
    supportFormatTag (some (experimentalSupportFormatTag enabled)) = some enabled := by
  cases enabled <;> rfl

theorem supportFormatTag_nil : supportFormatTag none = none := rfl

end GoLean.Encoding.Json.OptionMarkers
