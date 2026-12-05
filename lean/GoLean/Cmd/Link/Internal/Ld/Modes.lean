import GoLean.Strconv.QuoteString

namespace GoLean.Cmd.Link.Internal.Ld.Modes

private def bytes (s : String) : List Nat := s.toUTF8.data.toList.map UInt8.toNat

/-- Go 1.27.0 src/internal/platform/zosarch.go, recognized targets. -/
private def targets : List String := [
  "aix/ppc64", "android/386", "android/amd64", "android/arm", "android/arm64",
  "darwin/amd64", "darwin/arm64", "dragonfly/amd64", "freebsd/386", "freebsd/amd64",
  "freebsd/arm", "freebsd/arm64", "freebsd/riscv64", "illumos/amd64", "ios/amd64",
  "ios/arm64", "js/wasm", "linux/386", "linux/amd64", "linux/arm",
  "linux/arm64", "linux/loong64", "linux/mips", "linux/mips64", "linux/mips64le",
  "linux/mipsle", "linux/ppc64", "linux/ppc64le", "linux/riscv64", "linux/s390x",
  "linux/sparc64", "netbsd/386", "netbsd/amd64", "netbsd/arm", "netbsd/arm64",
  "openbsd/386", "openbsd/amd64", "openbsd/arm", "openbsd/arm64", "openbsd/ppc64",
  "openbsd/riscv64", "plan9/386", "plan9/amd64", "plan9/arm", "solaris/amd64",
  "wasip1/wasm", "windows/386", "windows/amd64", "windows/arm64"]

/-- Go 1.27.0 src/internal/platform/supported.go, gc linker build modes. -/
private def modeSupported (name os arch : String) : Bool :=
  let target := os ++ "/" ++ arch
  if !targets.contains target then false else
  match name with
  | "exe" => true
  | "c-archive" =>
    ["aix", "darwin", "ios", "windows"].contains os ||
      (os = "freebsd" && arch = "amd64") ||
      (os = "linux" && ["386", "amd64", "arm", "armbe", "arm64", "arm64be", "loong64",
        "ppc64", "ppc64le", "riscv64", "s390x"].contains arch)
  | "c-shared" => [
  "linux/amd64", "linux/arm", "linux/arm64", "linux/loong64", "linux/386",
  "linux/ppc64", "linux/ppc64le", "linux/riscv64", "linux/s390x", "android/amd64",
  "android/arm", "android/arm64", "android/386", "freebsd/amd64", "darwin/amd64",
  "darwin/arm64", "windows/amd64", "windows/386", "windows/arm64", "wasip1/wasm"].contains target
  | "pie" => [
  "linux/386", "linux/amd64", "linux/arm", "linux/arm64", "linux/loong64",
  "linux/ppc64", "linux/ppc64le", "linux/riscv64", "linux/s390x", "android/amd64",
  "android/arm", "android/arm64", "android/386", "freebsd/amd64", "darwin/amd64",
  "darwin/arm64", "ios/amd64", "ios/arm64", "aix/ppc64", "openbsd/arm64",
  "windows/386", "windows/amd64", "windows/arm64"].contains target
  | "shared" => [
  "linux/386", "linux/amd64", "linux/arm", "linux/arm64", "linux/ppc64",
  "linux/ppc64le", "linux/s390x"].contains target
  | "plugin" => [
  "linux/amd64", "linux/arm", "linux/arm64", "linux/386", "linux/loong64",
  "linux/riscv64", "linux/s390x", "linux/ppc64", "linux/ppc64le", "android/amd64",
  "android/386", "darwin/amd64", "darwin/arm64", "freebsd/amd64"].contains target
  | _ => false

/-- Go 1.27.0 src/cmd/link/internal/ld/config.go:61–78. -/
def buildModeString (mode : Nat) : String :=
  (["", "exe", "pie", "c-archive", "c-shared", "shared", "plugin"][mode]?).getD
    ("BuildMode(" ++ toString mode ++ ")")

/-- Go 1.27.0 src/cmd/link/internal/ld/config.go:104–114. -/
def linkModeString (mode : Nat) : String :=
  (["auto", "internal", "external"][mode]?).getD ("LinkMode(" ++ toString mode ++ ")")

private def buildMode (input : List Nat) : Option (Nat × String) :=
  ([(1, "exe"), (2, "pie"), (3, "c-archive"), (4, "c-shared"), (5, "shared"), (6, "plugin")].find?
    (fun p => bytes p.2 == input))

/-- Go 1.27.0 src/cmd/link/internal/ld/config.go:31–59. Reject unknown
tokens without assignment. For recognized tokens, assign before testing
platform support, and map exe to pie on darwin/arm64 and windows/arm64. -/
def buildModeSet (mode : Nat) (input : List Nat) (os arch : String) : Nat × List Nat :=
  match buildMode input with
  | none => (mode, bytes "invalid buildmode: " ++ GoLean.Strconv.QuoteString.quote input)
  | some (n, name) =>
    let mode := if n = 1 && arch = "arm64" && (os = "darwin" || os = "windows") then 2 else n
    let error := if modeSupported name os arch then [] else
      bytes (s!"buildmode {name} not supported on {os}/{arch}")
    (mode, error)

/-- Go 1.27.0 src/cmd/link/internal/ld/config.go:90–102. Assign a known
link mode or return an error without altering the receiver. -/
def linkModeSet (mode : Nat) (input : List Nat) : Nat × List Nat :=
  if input = bytes "auto" then (0, [])
  else if input = bytes "internal" then (1, [])
  else if input = bytes "external" then (2, [])
  else (mode, bytes "invalid linkmode: " ++ GoLean.Strconv.QuoteString.quote input)

theorem buildModeString_unset : buildModeString 0 = "" := rfl
theorem linkModeString_auto : linkModeString 0 = "auto" := rfl
theorem buildModeSet_darwinExe (mode : Nat) :
    buildModeSet mode (bytes "exe") "darwin" "arm64" = (2, []) := rfl
theorem linkModeSet_empty (mode : Nat) : (linkModeSet mode []).1 = mode := rfl

end GoLean.Cmd.Link.Internal.Ld.Modes
