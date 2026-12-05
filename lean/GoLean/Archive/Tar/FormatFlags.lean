import Init.Data.BitVec.Basic

namespace GoLean.Archive.Tar

/-- Go 1.27.0 archive/tar/format.go:108. Tests any overlap. -/
def formatHas (flags mask : BitVec width) : Bool := flags &&& mask != 0

/-- Go 1.27.0 archive/tar/format.go:109. Returns the updated receiver. -/
def formatMayBe (flags mask : BitVec width) : BitVec width := flags ||| mask

/-- Go 1.27.0 archive/tar/format.go:110. Returns the updated receiver. -/
def formatMayOnlyBe (flags mask : BitVec width) : BitVec width := flags &&& mask

/-- Go 1.27.0 archive/tar/format.go:111. Returns the updated receiver. -/
def formatMustNotBe (flags mask : BitVec width) : BitVec width := flags &&& ~~~mask

/-- Go 1.27.0 archive/tar/format.go:113–132. Unknown bits are ignored. -/
def formatString (flags : BitVec width) : String :=
  let names := [(1, "V7"), (2, "USTAR"), (4, "PAX"), (8, "GNU"), (16, "STAR")]
  let selected := names.filterMap fun (value, name) =>
    if formatHas flags (BitVec.ofNat width value) then some name else none
  match selected with
  | [] => "<unknown>"
  | [name] => name
  | _ => "(" ++ String.intercalate " | " selected ++ ")"

/-- Go 1.27.0 archive/tar/strconv.go:21–28. A byte below 128 decodes
literally. Any high byte starts or contributes to a non-ASCII rune, or
produces a replacement rune if UTF-8 is malformed. -/
def isASCII (bytes : List Nat) : Bool :=
  bytes.all fun b => b != 0 && b < 128

theorem formatHas_overlap (width : Nat) (flags mask : BitVec width) :
    formatHas flags mask = (flags &&& mask != 0) := rfl
theorem formatMayBe_union (width : Nat) (flags mask : BitVec width) :
    formatMayBe flags mask = flags ||| mask := rfl
theorem formatMayOnlyBe_intersection (width : Nat) (flags mask : BitVec width) :
    formatMayOnlyBe flags mask = flags &&& mask := rfl
theorem formatMustNotBe_difference (width : Nat) (flags mask : BitVec width) :
    formatMustNotBe flags mask = flags &&& ~~~mask := rfl

theorem formatString_unknown : formatString (0 : BitVec 64) = "<unknown>" := rfl
theorem formatString_order :
    formatString (31 : BitVec 64) = "(V7 | USTAR | PAX | GNU | STAR)" := rfl

theorem isASCII_cons (b : Nat) (tail : List Nat) :
    isASCII (b :: tail) = (b != 0 && b < 128 && isASCII tail) := rfl

end GoLean.Archive.Tar
