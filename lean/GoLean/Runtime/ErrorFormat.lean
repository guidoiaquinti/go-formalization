namespace GoLean.Runtime.ErrorFormat

/-- Type names and package identity already resolved from pinned Go runtime
metadata. Go 1.27.0 src/runtime/error.go:44–66. -/
def assertionError (iface : Option String) (concrete : Option String)
    (asserted missing : String) (samePackage : Bool) : String :=
  let stem := "interface conversion: "
  let face := iface.getD "interface"
  match concrete with
  | none => stem ++ face ++ " is nil, not " ++ asserted
  | some name =>
    if missing != "" then
      stem ++ name ++ " is not " ++ asserted ++ ": missing method " ++ missing
    else
      stem ++ face ++ " is " ++ name ++ ", not " ++ asserted ++
        if name != asserted then "" else
          if samePackage then " (types from different scopes)" else " (types from different packages)"

def errorString (value : String) : String := "runtime error: " ++ value
def plainError (value : String) : String := value

private def decimal (fuel value : Nat) (suffix : String) : String :=
  match fuel with
  | 0 => suffix
  | fuel + 1 =>
    let next := String.singleton (Char.ofNat (48 + value % 10)) ++ suffix
    if value < 10 then next else decimal fuel (value / 10) next

/-- Go 1.27.0 src/runtime/error.go:75–84. Return the offset and suffix of
the caller-provided buffer. Input is a uint64 and capacity is at least 20. -/
def itoa (size value : Nat) : Nat × String :=
  let result := decimal 20 value ""
  (size - result.length, result)

theorem assertion_nil (iface : Option String) (asserted missing : String) (pkg : Bool) :
    assertionError iface none asserted missing pkg =
      "interface conversion: " ++ iface.getD "interface" ++ " is nil, not " ++ asserted := rfl
theorem errorString_prefix (s : String) : errorString s = "runtime error: " ++ s := rfl
theorem plainError_identity (s : String) : plainError s = s := rfl
theorem itoa_zero (size : Nat) : itoa size 0 = (size - 1, "0") := rfl

end GoLean.Runtime.ErrorFormat
