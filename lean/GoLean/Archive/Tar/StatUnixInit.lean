import GoLean.Archive.Tar.StatUnix

namespace GoLean.Archive.Tar

inductive SysStatHook where
  | statUnix
  | other

/-- Go 1.27.0 archive/tar/stat_unix.go:18–20 installs the Unix stat hook. -/
def statUnixInit (_ : Option SysStatHook) : Option SysStatHook :=
  some .statUnix

def invokeSysStat (hook : Option SysStatHook) (metadata : Option UnixStatMetadata)
    (layout : UnixDeviceLayout) (flag : Nat) (header : UnixHeader α) :
    Except Unit (UnixHeader α) :=
  match hook with
  | some .statUnix => statUnix metadata layout flag header
  | _ => .ok header

theorem statUnixInit_installs (previous : Option SysStatHook) :
    statUnixInit previous = some .statUnix := rfl

theorem statUnixInit_delegates (previous : Option SysStatHook) (metadata : Option UnixStatMetadata)
    (layout : UnixDeviceLayout) (flag : Nat) (header : UnixHeader α) :
    invokeSysStat (statUnixInit previous) metadata layout flag header =
      statUnix metadata layout flag header := rfl

end GoLean.Archive.Tar
