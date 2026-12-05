import GoLean.Debug.ELF.HeaderEnums

namespace GoLean.Debug.ELF

private def dynTagNames : List (Nat × String) :=
  [(0, "DT_NULL"), (1, "DT_NEEDED"), (2, "DT_PLTRELSZ"),
   (3, "DT_PLTGOT"), (4, "DT_HASH"), (5, "DT_STRTAB"),
   (6, "DT_SYMTAB"), (7, "DT_RELA"), (8, "DT_RELASZ"),
   (9, "DT_RELAENT"), (10, "DT_STRSZ"), (11, "DT_SYMENT"),
   (12, "DT_INIT"), (13, "DT_FINI"), (14, "DT_SONAME"),
   (15, "DT_RPATH"), (16, "DT_SYMBOLIC"), (17, "DT_REL"),
   (18, "DT_RELSZ"), (19, "DT_RELENT"), (20, "DT_PLTREL"),
   (21, "DT_DEBUG"), (22, "DT_TEXTREL"), (23, "DT_JMPREL"),
   (24, "DT_BIND_NOW"), (25, "DT_INIT_ARRAY"), (26, "DT_FINI_ARRAY"),
   (27, "DT_INIT_ARRAYSZ"), (28, "DT_FINI_ARRAYSZ"), (29, "DT_RUNPATH"),
   (30, "DT_FLAGS"), (32, "DT_ENCODING"), (32, "DT_PREINIT_ARRAY"),
   (33, "DT_PREINIT_ARRAYSZ"), (34, "DT_SYMTAB_SHNDX"), (0x6000000d, "DT_LOOS"),
   (0x6ffff000, "DT_HIOS"), (0x6ffffd00, "DT_VALRNGLO"), (0x6ffffdf5, "DT_GNU_PRELINKED"),
   (0x6ffffdf6, "DT_GNU_CONFLICTSZ"), (0x6ffffdf7, "DT_GNU_LIBLISTSZ"), (0x6ffffdf8, "DT_CHECKSUM"),
   (0x6ffffdf9, "DT_PLTPADSZ"), (0x6ffffdfa, "DT_MOVEENT"), (0x6ffffdfb, "DT_MOVESZ"),
   (0x6ffffdfc, "DT_FEATURE"), (0x6ffffdfd, "DT_POSFLAG_1"), (0x6ffffdfe, "DT_SYMINSZ"),
   (0x6ffffdff, "DT_SYMINENT"), (0x6ffffdff, "DT_VALRNGHI"), (0x6ffffe00, "DT_ADDRRNGLO"),
   (0x6ffffef5, "DT_GNU_HASH"), (0x6ffffef6, "DT_TLSDESC_PLT"), (0x6ffffef7, "DT_TLSDESC_GOT"),
   (0x6ffffef8, "DT_GNU_CONFLICT"), (0x6ffffef9, "DT_GNU_LIBLIST"), (0x6ffffefa, "DT_CONFIG"),
   (0x6ffffefb, "DT_DEPAUDIT"), (0x6ffffefc, "DT_AUDIT"), (0x6ffffefd, "DT_PLTPAD"),
   (0x6ffffefe, "DT_MOVETAB"), (0x6ffffeff, "DT_SYMINFO"), (0x6ffffeff, "DT_ADDRRNGHI"),
   (0x6ffffff0, "DT_VERSYM"), (0x6ffffff9, "DT_RELACOUNT"), (0x6ffffffa, "DT_RELCOUNT"),
   (0x6ffffffb, "DT_FLAGS_1"), (0x6ffffffc, "DT_VERDEF"), (0x6ffffffd, "DT_VERDEFNUM"),
   (0x6ffffffe, "DT_VERNEED"), (0x6fffffff, "DT_VERNEEDNUM"), (0x70000000, "DT_LOPROC"),
   (0x7ffffffd, "DT_AUXILIARY"), (0x7ffffffe, "DT_USED"), (0x7fffffff, "DT_FILTER")]

def dynTagString (value : Int) : String :=
  formatEnumName (value % (2^32)).toNat dynTagNames false

theorem dynTagString_example : dynTagString 32 = "DT_ENCODING" := rfl

def dynTagGoString (value : Int) : String :=
  formatEnumName (value % (2^32)).toNat dynTagNames true

theorem dynTagGoString_example : dynTagGoString 31 = "elf.DT_FLAGS+1" := rfl

private def nTypeNames : List (Nat × String) :=
  [(1, "NT_PRSTATUS"), (2, "NT_FPREGSET"), (3, "NT_PRPSINFO")]

def nTypeString (value : Int) : String :=
  formatEnumName (value % (2^32)).toNat nTypeNames false

theorem nTypeString_example : nTypeString 0 = "0" := rfl

def nTypeGoString (value : Int) : String :=
  formatEnumName (value % (2^32)).toNat nTypeNames true

theorem nTypeGoString_example : nTypeGoString 4 = "elf.NT_PRPSINFO+1" := rfl

theorem formatEnumName_alias_exact :
    formatEnumName 3 [(3,"first"), (3,"alias")] true = "elf.first" := rfl

theorem formatEnumName_alias_fallback :
    formatEnumName 4 [(3,"first"), (3,"alias")] true = "elf.alias+1" := rfl

end GoLean.Debug.ELF
