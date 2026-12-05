namespace GoLean.Debug.Dwarf

/-- Pinned Go 1.27.0 attr_string.go:126–258, indexed by the attribute code. -/
private def attrNames : Array (Option String) := #[
    none, some "Sibling", some "Location", some "Name",
    none, none, none, none,
    none, some "Ordering", none, some "ByteSize",
    some "BitOffset", some "BitSize", none, none,
    some "StmtList", some "Lowpc", some "Highpc", some "Language",
    none, some "Discr", some "DiscrValue", some "Visibility",
    some "Import", some "StringLength", some "CommonRef", some "CompDir",
    some "ConstValue", some "ContainingType", some "DefaultValue", none,
    some "Inline", some "IsOptional", some "LowerBound", none,
    none, some "Producer", none, some "Prototyped",
    none, none, some "ReturnAddr", none,
    some "StartScope", none, some "StrideSize", some "UpperBound",
    none, some "AbstractOrigin", some "Accessibility", some "AddrClass",
    some "Artificial", some "BaseTypes", some "Calling", some "Count",
    some "DataMemberLoc", some "DeclColumn", some "DeclFile", some "DeclLine",
    some "Declaration", some "DiscrList", some "Encoding", some "External",
    some "FrameBase", some "Friend", some "IdentifierCase", some "MacroInfo",
    some "NamelistItem", some "Priority", some "Segment", some "Specification",
    some "StaticLink", some "Type", some "UseLocation", some "VarParam",
    some "Virtuality", some "VtableElemLoc", some "Allocated", some "Associated",
    some "DataLocation", some "Stride", some "Entrypc", some "UseUTF8",
    some "Extension", some "Ranges", some "Trampoline", some "CallColumn",
    some "CallFile", some "CallLine", some "Description", some "BinaryScale",
    some "DecimalScale", some "Small", some "DecimalSign", some "DigitCount",
    some "PictureString", some "Mutable", some "ThreadsScaled", some "Explicit",
    some "ObjectPointer", some "Endianity", some "Elemental", some "Pure",
    some "Recursive", some "Signature", some "MainSubprogram", some "DataBitOffset",
    some "ConstExpr", some "EnumClass", some "LinkageName", some "StringLengthBitSize",
    some "StringLengthByteSize", some "Rank", some "StrOffsetsBase", some "AddrBase",
    some "RnglistsBase", none, some "DwoName", some "Reference",
    some "RvalueReference", some "Macros", some "CallAllCalls", some "CallAllSourceCalls",
    some "CallAllTailCalls", some "CallReturnPC", some "CallValue", some "CallOrigin",
    some "CallParameter", some "CallPC", some "CallTailCall", some "CallTarget",
    some "CallTargetClobbered", some "CallDataLocation", some "CallDataValue", some "Noreturn",
    some "Alignment", some "ExportSymbols", some "Deleted", some "Defaulted",
    some "LoclistsBase"]

private def attrName (value : BitVec 32) : Option String :=
  (attrNames[value.toNat]?).join

/-- Go 1.27.0 src/debug/dwarf/attr_string.go:260–265. Unknown attributes
are unsigned 32-bit values formatted in decimal. -/
def attrString (value : BitVec 32) : String :=
  (attrName value).getD ("Attr(" ++ toString value.toNat ++ ")")

/-- Go 1.27.0 src/debug/dwarf/const.go:141–146. Construct the qualified
identifier for known attributes and preserve the numeric fallback otherwise. -/
def attrGoString (value : BitVec 32) : String :=
  match attrName value with
  | some name => "dwarf.Attr" ++ name
  | none => "dwarf." ++ attrString value

private def classNames : Array String := #[
    "ClassUnknown", "ClassAddress", "ClassBlock", "ClassConstant",
    "ClassExprLoc", "ClassFlag", "ClassLinePtr", "ClassLocListPtr",
    "ClassMacPtr", "ClassRangeListPtr", "ClassReference", "ClassReferenceSig",
    "ClassString", "ClassReferenceAlt", "ClassStringAlt", "ClassAddrPtr",
    "ClassLocList", "ClassRngList", "ClassRngListsPtr", "ClassStrOffsetsPtr"]

/-- Go 1.27.0 src/debug/dwarf/class_string.go:37–43. Class codes are
signed machine integers. -/
def classString (value : Int) : String :=
  if value ≥ 0 then
    (classNames[value.toNat]?).getD ("Class(" ++ toString value ++ ")")
  else "Class(" ++ toString value ++ ")"

/-- Go 1.27.0 src/debug/dwarf/entry.go:375–377. Qualify the class string. -/
def classGoString (value : Int) : String :=
  "dwarf." ++ classString value

set_option maxRecDepth 2048 in
theorem attrString_max : attrString 0xffffffff = "Attr(4294967295)" := rfl

set_option maxRecDepth 2048 in
theorem attrGoString_sibling : attrGoString 1 = "dwarf.AttrSibling" := rfl

theorem classString_negative (value : Int) (negative : value < 0) :
    classString value = "Class(" ++ toString value ++ ")" := by
  simp [classString, Int.not_le.mpr negative]

theorem classGoString_prefix (value : Int) : classGoString value = "dwarf." ++ classString value := rfl

end GoLean.Debug.Dwarf
