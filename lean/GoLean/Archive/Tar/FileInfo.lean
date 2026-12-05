namespace GoLean.Archive.Tar

private def hasBit (word bit : Nat) : Bool := word &&& 2^bit != 0

private def modeFromHeader (mode flag : Nat) : Nat :=
  let perms := mode % 512
  let special := (if hasBit mode 11 then 2^23 else 0) +
    (if hasBit mode 10 then 2^22 else 0) + (if hasBit mode 9 then 2^20 else 0)
  let typed := match (mode % 2^32) / 4096 with
    | 4 => 2^31
    | 1 => 2^25
    | 10 => 2^27
    | 6 => 2^26
    | 2 => 2^26 + 2^21
    | 12 => 2^24
    | _ => 0
  let flagged := match flag with
    | 50 => 2^27
    | 51 => 2^26 + 2^21
    | 52 => 2^26
    | 53 => 2^31
    | 54 => 2^25
    | _ => 0
  perms ||| special ||| typed ||| flagged

private def base (name : String) : String :=
  let parts := (name.splitOn "/").filter (· != "")
  parts.getLastD (if name.isEmpty then "." else "/")

structure TarInfo where
  name : String
  size : Int
  mode : Nat
  isDir : Bool
  modification : Int

structure TarHeaderInfo where
  name : String
  size : Int
  mode : Nat
  flag : Nat
  modification : Int

/-- Go 1.27.0 archive/tar/common.go:540–610. Projects the currently referenced
header. The bounded name domain excludes parent traversal in directory names. -/
def headerFileInfo (h : TarHeaderInfo) : TarInfo :=
  let mode := modeFromHeader h.mode h.flag
  ⟨base h.name, h.size, mode, hasBit mode 31, h.modification⟩

private def typeMask : Nat := 2^31 + 2^27 + 2^26 + 2^25 + 2^24 + 2^21 + 2^19

structure InfoHeader where
  name : String
  mode : Nat
  kind : Nat
  size : Int
  link : String
  modified : Int
  uid : Nat := 0
  gid : Nat := 0
  user : Nat := 0
  group : Nat := 0
  access : Int := 0
  change : Int := 0
  maps : Nat := 0
  device : Nat := 0

structure InfoSource where
  info : TarInfo
  sys : Nat
  names : Nat
  stat : Nat
  originalFlag : Nat
  link : String

structure InfoResult where
  header : Option InfoHeader
  error : String
  trace : String

/-- Go 1.27.0 archive/tar/common.go:648–727. Synthetic callbacks have fixed
results; trace letters record the order in which the source accesses them. -/
def fileInfoHeader (source : Option InfoSource) : InfoResult := Id.run do
  let some input := source | return ⟨none, "nil", ""⟩
  let info := input.info
  let mode := info.mode
  let mut trace := "MNT"
  let mut name := info.name
  let mut size := 0
  let mut link := ""
  let mut kind := 0
  if (mode &&& typeMask) == 0 then
    kind := 48
    size := info.size
    trace := trace ++ "Z"
  else
    trace := trace ++ "D"
    if info.isDir then
      kind := 53
      name := name ++ "/"
    else if hasBit mode 27 then
      kind := 50
      link := input.link
    else if hasBit mode 26 then kind := if hasBit mode 21 then 51 else 52
    else if hasBit mode 25 then kind := 54
    else if hasBit mode 24 then return ⟨none, "socket", trace⟩
    else return ⟨none, "mode", trace⟩
  let perms := mode % 512 + (if hasBit mode 23 then 2048 else 0) +
    (if hasBit mode 22 then 1024 else 0) + (if hasBit mode 20 then 512 else 0)
  trace := trace ++ "S"
  let mut result : InfoHeader := ⟨name, perms, kind, size, link, info.modification, 0, 0, 0, 0, 0, 0, 0, 0⟩
  if input.sys != 0 then
    result := {result with uid := 101, gid := 202, user := 1, group := 2, access := -40, change := 70, maps := input.sys}
    if input.originalFlag == 49 then
      result := {result with kind := 49, size := 0, link := "saved"}
  if input.names != 0 then
    trace := trace ++ "G"
    if input.names == 2 then return ⟨none, "group", trace⟩
    trace := trace ++ "U"
    if input.names == 3 then return ⟨none, "user", trace⟩
    result := {result with user := 3, group := 4}
  if input.stat != 0 then
    trace := trace ++ (if input.names == 0 then "L" else "H")
    result := {result with device := 17}
    if input.stat == 2 then return ⟨some result, "stat", trace⟩
  return ⟨some result, "ok", trace⟩

theorem headerFileInfo_size (h : TarHeaderInfo) : (headerFileInfo h).size = h.size := rfl
theorem fileInfoHeader_nil : fileInfoHeader none = ⟨none, "nil", ""⟩ := rfl

end GoLean.Archive.Tar
