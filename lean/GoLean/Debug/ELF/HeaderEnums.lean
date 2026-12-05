namespace GoLean.Debug.ELF

/-- Formats an ELF enumeration by exact match, then by the closest preceding name. -/
def formatEnumName (value : Nat) (names : List (Nat × String)) (goSyntax : Bool) : String :=
  let qualify (name : String) := if goSyntax then "elf." ++ name else name
  match names.find? (fun entry => entry.1 == value) with
  | some (_, name) => qualify name
  | none =>
    match names.reverse.find? (fun entry => entry.1 < value) with
    | some (base, name) => qualify name ++ "+" ++ toString (value - base)
    | none => toString value

private def classNames : List (Nat × String) :=
  [(0, "ELFCLASSNONE"), (1, "ELFCLASS32"), (2, "ELFCLASS64")]

private def dataNames : List (Nat × String) :=
  [(0, "ELFDATANONE"), (1, "ELFDATA2LSB"), (2, "ELFDATA2MSB")]

private def osabiNames : List (Nat × String) :=
  [(0, "ELFOSABI_NONE"), (1, "ELFOSABI_HPUX"), (2, "ELFOSABI_NETBSD"),
   (3, "ELFOSABI_LINUX"), (4, "ELFOSABI_HURD"), (5, "ELFOSABI_86OPEN"),
   (6, "ELFOSABI_SOLARIS"), (7, "ELFOSABI_AIX"), (8, "ELFOSABI_IRIX"),
   (9, "ELFOSABI_FREEBSD"), (10, "ELFOSABI_TRU64"), (11, "ELFOSABI_MODESTO"),
   (12, "ELFOSABI_OPENBSD"), (13, "ELFOSABI_OPENVMS"), (14, "ELFOSABI_NSK"),
   (15, "ELFOSABI_AROS"), (16, "ELFOSABI_FENIXOS"), (17, "ELFOSABI_CLOUDABI"),
   (97, "ELFOSABI_ARM"), (255, "ELFOSABI_STANDALONE")]

private def versionNames : List (Nat × String) := [(0, "EV_NONE"), (1, "EV_CURRENT")]

def classString (value : UInt8) : String := formatEnumName value.toNat classNames false
def classGoString (value : UInt8) : String := formatEnumName value.toNat classNames true
def dataString (value : UInt8) : String := formatEnumName value.toNat dataNames false
def dataGoString (value : UInt8) : String := formatEnumName value.toNat dataNames true
def osabiString (value : UInt8) : String := formatEnumName value.toNat osabiNames false
def osabiGoString (value : UInt8) : String := formatEnumName value.toNat osabiNames true
def versionString (value : UInt8) : String := formatEnumName value.toNat versionNames false
def versionGoString (value : UInt8) : String := formatEnumName value.toNat versionNames true

theorem classString_64 : classString 2 = "ELFCLASS64" := rfl
theorem classGoString_gap : classGoString 3 = "elf.ELFCLASS64+1" := rfl
theorem dataString_msb : dataString 2 = "ELFDATA2MSB" := rfl
theorem dataGoString_lsb : dataGoString 1 = "elf.ELFDATA2LSB" := rfl
theorem osabiString_arm : osabiString 97 = "ELFOSABI_ARM" := rfl
theorem osabiGoString_gap : osabiGoString 254 = "elf.ELFOSABI_ARM+157" := rfl
theorem versionString_current : versionString 1 = "EV_CURRENT" := rfl
theorem versionGoString_gap : versionGoString 2 = "elf.EV_CURRENT+1" := rfl

end GoLean.Debug.ELF
