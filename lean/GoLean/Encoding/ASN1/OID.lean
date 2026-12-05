namespace GoLean.Encoding.ASN1

/-- Go 1.27.0 asn1.go:229–231. -/
def objectIdentifierEqual (left right : List Nat) : Bool := left == right

/-- Go 1.27.0 asn1.go:233–245, on nonnegative arcs. -/
def objectIdentifierString (arcs : List Nat) : String :=
  String.intercalate "." (arcs.map toString)

private def digitCount (n : Nat) : Nat → Nat
  | 0 => 1
  | fuel + 1 => if n < 128 then 1 else digitCount (n / 128) fuel + 1

/-- Go 1.27.0 marshal.go:166–177, on nonnegative int64. -/
def base128IntLength (n : Nat) : Nat := digitCount n 9

theorem base128IntLength_zero : base128IntLength 0 = 1 := rfl

/-- Go 1.27.0 marshal.go:179–192. The input integer is nonnegative int64. -/
def appendBase128Int (dst : List Nat) (n : Nat) : List Nat :=
  dst ++ ((List.range (base128IntLength n)).reverse.map fun i =>
    (n / 128^i) % 128 + if i = 0 then 0 else 128)

/-- Go 1.27.0 marshal.go:288–308, on nonnegative arcs without native-int
overflow when the first two arcs are combined. -/
def makeObjectIdentifier : List Nat → Except String (List Nat)
  | first :: second :: rest =>
    if first > 2 || (first < 2 && second ≥ 40) then .error "invalid object identifier"
    else .ok (rest.foldl appendBase128Int (appendBase128Int [] (40*first + second)))
  | _ => .error "invalid object identifier"

theorem objectIdentifierEqual_self (arcs : List Nat) :
    objectIdentifierEqual arcs arcs = true := by simp [objectIdentifierEqual]
theorem objectIdentifierString_example :
    objectIdentifierString [1,2,840,113549] = "1.2.840.113549" := rfl
theorem appendBase128Int_zero (dst : List Nat) :
    appendBase128Int dst 0 = dst ++ [0] := rfl
theorem makeObjectIdentifier_pair :
    makeObjectIdentifier [1,39] = .ok [79] := rfl

end GoLean.Encoding.ASN1
