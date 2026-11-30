namespace GoLean.Encoding.Json.TypedOptions

inductive Entry where
  | marshal (identity : Nat)
  | unmarshal (identity : Nat)
deriving DecidableEq

def withMarshalers (identity : Nat) : Entry := .marshal identity

def withUnmarshalers (identity : Nat) : Entry := .unmarshal identity

def marshalersJSONOptions (identity : Nat) : Nat := identity

def unmarshalersJSONOptions (identity : Nat) : Nat := identity

structure Options where
  marshaler : Option Nat
  unmarshaler : Option Nat

/-- Models the two lookup branches installed by the package initializer. -/
def getUnknownOption (options : Options) (marshal : Bool) : Nat × Bool :=
  let value := if marshal then options.marshaler else options.unmarshaler
  (value.getD 0,value.isSome)

/-- Models the two join branches installed by the package initializer. -/
def joinUnknownOption (options : Options) (entry : Entry) : Options :=
  match entry with
  | .marshal identity => { options with marshaler := some identity }
  | .unmarshal identity => { options with unmarshaler := some identity }

def initOptions : (Options → Bool → Nat × Bool) × (Options → Entry → Options) :=
  (getUnknownOption,joinUnknownOption)

theorem withMarshalers_nil : withMarshalers 0 = .marshal 0 := rfl
theorem withUnmarshalers_nil : withUnmarshalers 0 = .unmarshal 0 := rfl
theorem marshalersJSONOptions_noEffect (identity : Nat) : marshalersJSONOptions identity = identity := rfl
theorem unmarshalersJSONOptions_noEffect (identity : Nat) : unmarshalersJSONOptions identity = identity := rfl
theorem initOptions_typedNil :
    let options := initOptions.2 ⟨none,none⟩ (.marshal 0)
    initOptions.1 options true = (0,true) ∧ initOptions.1 options false = (0,false) :=
  ⟨rfl,rfl⟩

end GoLean.Encoding.Json.TypedOptions
