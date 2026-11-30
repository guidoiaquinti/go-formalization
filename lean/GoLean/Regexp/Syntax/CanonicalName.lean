namespace GoLean.Regexp.Syntax

private def separator (byte : Nat) : Bool :=
  byte == 95 || byte == 45 || byte == 32

private def upperASCII (byte : Nat) : Nat :=
  if 97 ≤ byte ∧ byte ≤ 122 then byte - 32 else byte

private def lowerASCII (byte : Nat) : Nat :=
  if 65 ≤ byte ∧ byte ≤ 90 then byte + 32 else byte

private def scanName (first : Bool) : List Nat → List Nat
  | [] => []
  | byte :: rest =>
    if separator byte then scanName first rest
    else (if first then upperASCII byte else lowerASCII byte) :: scanName false rest

/-- Go 1.27.0 regexp/syntax/parse.go:1680–1715, projected to returned bytes. -/
def canonicalName (raw : List Nat) : List Nat := scanName true raw

private theorem scanName_filter (raw : List Nat) (first : Bool) :
    scanName first raw =
      match raw.filter (fun byte => !separator byte) with
      | [] => []
      | byte :: rest =>
        (if first then upperASCII byte else lowerASCII byte) :: rest.map lowerASCII := by
  induction raw generalizing first with
  | nil => rfl
  | cons byte rest ih =>
    cases sep : separator byte with
    | true => simpa [scanName, sep] using ih first
    | false =>
      simp only [scanName, sep, Bool.false_eq_true, ite_false, List.filter_cons, Bool.not_false, ite_true]
      rw [ih false]
      cases rest.filter (fun byte => !separator byte) <;> rfl

theorem canonicalName_filter (raw : List Nat) :
    canonicalName raw =
      match raw.filter (fun byte => !separator byte) with
      | [] => []
      | byte :: rest => upperASCII byte :: rest.map lowerASCII :=
  scanName_filter raw true

end GoLean.Regexp.Syntax
