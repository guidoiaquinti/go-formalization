import GoLean.Debug.ELF.HeaderEnums

namespace GoLean.Debug.ELF

private def symBindNames : List (Nat × String) :=
  [(0, "STB_LOCAL"), (1, "STB_GLOBAL"), (2, "STB_WEAK"),
   (10, "STB_LOOS"), (12, "STB_HIOS"), (13, "STB_LOPROC"),
   (15, "STB_HIPROC")]

def symBindString (value : Int) : String :=
  formatEnumName (value % (2^32)).toNat symBindNames false

theorem symBindString_example : symBindString 3 = "STB_WEAK+1" := rfl

def symBindGoString (value : Int) : String :=
  formatEnumName (value % (2^32)).toNat symBindNames true

theorem symBindGoString_example : symBindGoString 3 = "elf.STB_WEAK+1" := rfl

private def symTypeNames : List (Nat × String) :=
  [(0, "STT_NOTYPE"), (1, "STT_OBJECT"), (2, "STT_FUNC"),
   (3, "STT_SECTION"), (4, "STT_FILE"), (5, "STT_COMMON"),
   (6, "STT_TLS"), (8, "STT_RELC"), (9, "STT_SRELC"),
   (10, "STT_LOOS"), (12, "STT_HIOS"), (13, "STT_LOPROC"),
   (15, "STT_HIPROC")]

def symTypeString (value : Int) : String :=
  formatEnumName (value % (2^32)).toNat symTypeNames false

theorem symTypeString_example : symTypeString 7 = "STT_TLS+1" := rfl

def symTypeGoString (value : Int) : String :=
  formatEnumName (value % (2^32)).toNat symTypeNames true

theorem symTypeGoString_example : symTypeGoString 7 = "elf.STT_TLS+1" := rfl

private def symVisNames : List (Nat × String) :=
  [(0x0, "STV_DEFAULT"), (0x1, "STV_INTERNAL"), (0x2, "STV_HIDDEN"),
   (0x3, "STV_PROTECTED")]

def symVisString (value : Int) : String :=
  formatEnumName (value % (2^32)).toNat symVisNames false

theorem symVisString_example : symVisString 4 = "STV_PROTECTED+1" := rfl

def symVisGoString (value : Int) : String :=
  formatEnumName (value % (2^32)).toNat symVisNames true

theorem symVisGoString_example : symVisGoString 4 = "elf.STV_PROTECTED+1" := rfl

private def compressionTypeNames : List (Nat × String) :=
  [(1, "COMPRESS_ZLIB"), (2, "COMPRESS_ZSTD"), (0x60000000, "COMPRESS_LOOS"),
   (0x6fffffff, "COMPRESS_HIOS"), (0x70000000, "COMPRESS_LOPROC"), (0x7fffffff, "COMPRESS_HIPROC")]

def compressionTypeString (value : Int) : String :=
  formatEnumName (value % (2^32)).toNat compressionTypeNames false

theorem compressionTypeString_example : compressionTypeString 1 = "COMPRESS_ZLIB" := rfl

def compressionTypeGoString (value : Int) : String :=
  formatEnumName (value % (2^32)).toNat compressionTypeNames true

theorem compressionTypeGoString_example : compressionTypeGoString 0 = "0" := rfl

def stBind (info : UInt8) : Nat := (info >>> 4).toNat
def stType (info : UInt8) : Nat := (info &&& 15).toNat
def stVisibility (other : UInt8) : Nat := (other &&& 3).toNat

def stInfo (bind typ : Int) : UInt8 :=
  (UInt8.ofNat (bind % 256).toNat <<< 4) ||| (UInt8.ofNat (typ % 256).toNat &&& 15)

theorem stBind_example : stBind 171 = 10 := rfl
theorem stType_example : stType 171 = 11 := rfl
theorem stVisibility_example : stVisibility 171 = 3 := rfl
theorem stInfo_example : stInfo (-6) 27 = 171 := rfl

end GoLean.Debug.ELF
