namespace GoLean.Crypto.Internal.Fips140Deps.Godebug

structure Setting where
  input : String
  initialized : Bool
  deriving DecidableEq

def new (name : String) : Setting := ⟨name, false⟩

private def lookup (name environment : String) : String :=
  ((environment.splitOn ",").reverse.findSome? fun field =>
    match field.splitOn "=" with
    | key :: value :: rest =>
      if key == name then some ((String.intercalate "=" (value :: rest)).splitOn "#").head! else none
    | _ => none).getD ""

/-- The caller provides membership in the pinned documented-name table.
Active bisect filters are outside this value model. -/
def settingValue (s : Setting) (documented : Bool) (environment : String) :
    Setting × Except String String :=
  let allowUnknown := s.input.startsWith "#"
  let key := if allowUnknown then s.input.drop 1 |>.toString else s.input
  let started := { s with initialized := true }
  if !s.initialized && !documented && !allowUnknown then
    (started, .error ("godebug: Value of name not listed in godebugs.All: " ++ s.input))
  else
    (started, .ok (lookup key environment))

def value (name : String) (documented : Bool) (environment : String) : Except String String :=
  (settingValue (new name) documented environment).2

theorem new_preservesName (name : String) : (new name).input = name := rfl

theorem settingValue_starts (setting : Setting) (documented : Bool) (env : String) :
    (settingValue setting documented env).1.initialized = true := by
  simp only [settingValue]
  split <;> rfl

theorem value_wraps (name : String) (documented : Bool) (env : String) :
    value name documented env = (settingValue (new name) documented env).2 := rfl

end GoLean.Crypto.Internal.Fips140Deps.Godebug
