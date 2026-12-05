namespace GoLean.Cmd.Link.Internal.Ld.LinkPolicy

structure Config where
  os : String
  arch : String
  buildMode : Nat
  msan : Bool
  asan : Bool
  cgo : Bool
  shared : Bool
  unknownObject : Bool
  failedImports : Bool
  externalObject : Bool
  preferExternal : Bool

private def platformRequiresExternal (os arch : String) : Bool :=
  (os = "android" && arch != "arm64") || (os = "ios" && arch = "arm64")

private def cgoRequiresExternal (os arch : String) : Bool :=
  ["mips", "mipsle", "mips64", "mips64le"].contains arch ||
    (os = "aix" && arch = "ppc64") || os = "android" || os = "dragonfly"

private def internalPIE (os arch : String) : Bool :=
  ["android/arm64", "darwin/amd64", "darwin/arm64", "linux/amd64", "linux/arm64",
    "linux/loong64", "linux/ppc64", "linux/ppc64le", "linux/s390x",
    "windows/386", "windows/amd64", "windows/arm64"].contains (os ++ "/" ++ arch)

private def modeReason (c : Config) : Option String :=
  match c.buildMode with
  | 2 => if internalPIE c.os c.arch then none else some "buildmode=pie"
  | 3 => some "buildmode=c-archive"
  | 4 => if c.arch = "wasm" then none else some "buildmode=c-shared"
  | 5 => some "buildmode=shared"
  | 6 => some "buildmode=plugin"
  | _ => none

/-- Go 1.27.0 src/cmd/link/internal/ld/config.go:118–181. Return the first
reason requiring an external linker. The failed-import fixture uses two named packages. -/
def mustLinkExternal (c : Config) : Option String :=
  if platformRequiresExternal c.os c.arch then some s!"{c.os}/{c.arch} requires external linking"
  else if c.msan then some "msan"
  else if c.asan then some "asan"
  else if c.cgo && cgoRequiresExternal c.os c.arch then some (c.arch ++ " does not support internal cgo")
  else (modeReason c).orElse fun _ =>
    if c.shared then some "dynamically linking with a shared library"
    else if c.unknownObject then some "some input objects have an unrecognized file format"
    else if c.failedImports then some "some packages could not be built to support internal linking ([one/pkg two/pkg])"
    else none

/-- Go 1.27.0 src/cmd/link/internal/ld/config.go:187–219. Observe final
mode and any fatal message after the mode has been assigned. -/
def determineLinkMode (c : Config) (initial env : Nat) : Nat × Option String :=
  let reason := mustLinkExternal c
  let via := if initial = 0 && (env = 0 || env = 1) then "via GO_EXTLINK_ENABLED " else ""
  let mode := if initial != 0 then initial
    else if env = 0 then 1
    else if env = 1 || reason.isSome || (c.cgo && (c.externalObject || c.preferExternal)) then 2
    else 1
  let fatal := if mode = 1 then
    reason.map (fun r => "internal linking requested " ++ via ++ "but external linking required: " ++ r)
    else none
  (mode, fatal)

theorem mustLinkExternal_msan (c : Config)
    (platformOK : platformRequiresExternal c.os c.arch = false) (enabled : c.msan = true) :
    mustLinkExternal c = some "msan" := by simp [mustLinkExternal, platformOK, enabled]

theorem determineLinkMode_explicitExternal (c : Config) (env : Nat) :
    determineLinkMode c 2 env = (2, none) := rfl

end GoLean.Cmd.Link.Internal.Ld.LinkPolicy
