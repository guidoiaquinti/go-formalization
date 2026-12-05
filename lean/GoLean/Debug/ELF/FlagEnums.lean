namespace GoLean.Debug.ELF

private def collectFlags (goSyntax : Bool) (remaining : UInt32) :
    List (UInt32 × String) → List String × UInt32
  | [] => ([], remaining)
  | (mask, name) :: names =>
    if (remaining &&& mask) == mask then
      let (rest, tailMask) := collectFlags goSyntax (remaining - mask) names
      ((if goSyntax then "elf." ++ name else name) :: rest, tailMask)
    else collectFlags goSyntax remaining names

/-- Formats nonempty flag names in table order, consuming matched masks. -/
def flagName (value : UInt32) (names : List (UInt32 × String)) (goSyntax : Bool) : String :=
  let (parts, remaining) := collectFlags goSyntax value names
  let hex := "0x" ++ String.ofList (Nat.toDigits 16 remaining.toNat)
  String.intercalate "+" (if parts.isEmpty || remaining != 0 then parts ++ [hex] else parts)

theorem flagName_overlap :
    flagName 7 [(3, "pair"), (1, "first")] true = "elf.pair+0x4" := rfl

private def progFlagNames : List (UInt32 × String) :=
  [(0x1, "PF_X"), (0x2, "PF_W"), (0x4, "PF_R")]

def progFlagString (value : UInt32) : String :=
  flagName value progFlagNames false

theorem progFlagString_example : progFlagString 7 = "PF_X+PF_W+PF_R" := rfl

def progFlagGoString (value : UInt32) : String :=
  flagName value progFlagNames true

theorem progFlagGoString_example : progFlagGoString 7 = "elf.PF_X+elf.PF_W+elf.PF_R" := rfl

private def sectionFlagNames : List (UInt32 × String) :=
  [(0x1, "SHF_WRITE"), (0x2, "SHF_ALLOC"), (0x4, "SHF_EXECINSTR"),
   (0x10, "SHF_MERGE"), (0x20, "SHF_STRINGS"), (0x40, "SHF_INFO_LINK"),
   (0x80, "SHF_LINK_ORDER"), (0x100, "SHF_OS_NONCONFORMING"), (0x200, "SHF_GROUP"),
   (0x400, "SHF_TLS"), (0x800, "SHF_COMPRESSED")]

def sectionFlagString (value : UInt32) : String :=
  flagName value sectionFlagNames false

theorem sectionFlagString_example : sectionFlagString 9 = "SHF_WRITE+0x8" := rfl

def sectionFlagGoString (value : UInt32) : String :=
  flagName value sectionFlagNames true

theorem sectionFlagGoString_example : sectionFlagGoString 9 = "elf.SHF_WRITE+0x8" := rfl

private def dynFlagNames : List (UInt32 × String) :=
  [(0x0001, "DF_ORIGIN"), (0x0002, "DF_SYMBOLIC"), (0x0004, "DF_TEXTREL"),
   (0x0008, "DF_BIND_NOW"), (0x0010, "DF_STATIC_TLS")]

def dynFlagString (value : Int) : String :=
  flagName (UInt32.ofNat (value % (2^32)).toNat) dynFlagNames false

theorem dynFlagString_example : dynFlagString 24 = "DF_BIND_NOW+DF_STATIC_TLS" := rfl

def dynFlagGoString (value : Int) : String :=
  flagName (UInt32.ofNat (value % (2^32)).toNat) dynFlagNames true

theorem dynFlagGoString_example : dynFlagGoString 24 = "elf.DF_BIND_NOW+elf.DF_STATIC_TLS" := rfl

private def dynFlag1Names : List (UInt32 × String) :=
  [(0x00000001, "DF_1_NOW"), (0x00000002, "DF_1_GLOBAL"), (0x00000004, "DF_1_GROUP"),
   (0x00000008, "DF_1_NODELETE"), (0x00000010, "DF_1_LOADFLTR"), (0x00000020, "DF_1_INITFIRST"),
   (0x00000040, "DF_1_NOOPEN"), (0x00000080, "DF_1_ORIGIN"), (0x00000100, "DF_1_DIRECT"),
   (0x00000200, "DF_1_TRANS"), (0x00000400, "DF_1_INTERPOSE"), (0x00000800, "DF_1_NODEFLIB"),
   (0x00001000, "DF_1_NODUMP"), (0x00002000, "DF_1_CONFALT"), (0x00004000, "DF_1_ENDFILTEE"),
   (0x00008000, "DF_1_DISPRELDNE"), (0x00010000, "DF_1_DISPRELPND"), (0x00020000, "DF_1_NODIRECT"),
   (0x00040000, "DF_1_IGNMULDEF"), (0x00080000, "DF_1_NOKSYMS"), (0x00100000, "DF_1_NOHDR"),
   (0x00200000, "DF_1_EDITED"), (0x00400000, "DF_1_NORELOC"), (0x00800000, "DF_1_SYMINTPOSE"),
   (0x01000000, "DF_1_GLOBAUDIT"), (0x02000000, "DF_1_SINGLETON"), (0x04000000, "DF_1_STUB"),
   (0x08000000, "DF_1_PIE"), (0x10000000, "DF_1_KMOD"), (0x20000000, "DF_1_WEAKFILTER"),
   (0x40000000, "DF_1_NOCOMMON")]

def dynFlag1String (value : UInt32) : String :=
  flagName value dynFlag1Names false

theorem dynFlag1String_example : dynFlag1String 2147483649 = "DF_1_NOW+0x80000000" := rfl

def dynFlag1GoString (value : UInt32) : String :=
  flagName value dynFlag1Names true

theorem dynFlag1GoString_example : dynFlag1GoString 2147483649 = "elf.DF_1_NOW+0x80000000" := rfl

def flagFixtureNames : Nat → List (UInt32 × String)
  | 0 => []
  | 1 => [(4, "four"), (1, "one"), (2, "two")]
  | 2 => [(3, "pair"), (1, "first"), (3, "repeat"), (12, "secondPair")]
  | _ => [(0, "zero"), (1, "one"), (1, "repeat"), (0, "lastZero")]

end GoLean.Debug.ELF
