namespace GoLean.Encoding.Json.ValueMeta

def isLegacyEmpty (kind length : Nat) (zero isNil : Bool) : Bool :=
  if 1 ≤ kind && kind ≤ 14 then zero
  else if [17,21,23,24].contains kind then length == 0
  else if kind == 20 || kind == 22 then isNil
  else false

def sliceLen (kind length : Nat) : Nat :=
  if kind == 23 then length else 0

def indirectType (kind : Nat) (named : Bool) : Bool :=
  kind == 22 && !named

def isAnyType (methods : Nat) : Bool := methods == 0

def len64 (bytes : List Nat) : Nat := bytes.length

theorem isLegacyEmpty_struct : isLegacyEmpty 25 0 true true = false := rfl
theorem sliceLen_array (n : Nat) : sliceLen 17 n = 0 := rfl
theorem indirectType_named : indirectType 22 true = false := rfl
theorem isAnyType_method : isAnyType 1 = false := rfl
theorem len64_nul (bytes : List Nat) : len64 (0 :: bytes) = len64 bytes + 1 := rfl

end GoLean.Encoding.Json.ValueMeta
