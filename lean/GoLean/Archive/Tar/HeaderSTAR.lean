import GoLean.Archive.Tar.BlockViews

namespace GoLean.Archive.Tar

/-- Go 1.27.0 archive/tar/format.go:281. The view shares the header block. -/
def headerSTARV7 (_ : List Nat) : BlockView := ⟨0, 512⟩

/-- Go 1.27.0 archive/tar/format.go:282. The view shares the header block. -/
def headerSTARMagic (_ : List Nat) : BlockView := ⟨257, 6⟩

/-- Go 1.27.0 archive/tar/format.go:283. The view shares the header block. -/
def headerSTARVersion (_ : List Nat) : BlockView := ⟨263, 2⟩

/-- Go 1.27.0 archive/tar/format.go:284. The view shares the header block. -/
def headerSTARUserName (_ : List Nat) : BlockView := ⟨265, 32⟩

/-- Go 1.27.0 archive/tar/format.go:285. The view shares the header block. -/
def headerSTARGroupName (_ : List Nat) : BlockView := ⟨297, 32⟩

/-- Go 1.27.0 archive/tar/format.go:286. The view shares the header block. -/
def headerSTARDevMajor (_ : List Nat) : BlockView := ⟨329, 8⟩

/-- Go 1.27.0 archive/tar/format.go:287. The view shares the header block. -/
def headerSTARDevMinor (_ : List Nat) : BlockView := ⟨337, 8⟩

/-- Go 1.27.0 archive/tar/format.go:288. The view shares the header block. -/
def headerSTARPrefix (_ : List Nat) : BlockView := ⟨345, 131⟩

/-- Go 1.27.0 archive/tar/format.go:289. The view shares the header block. -/
def headerSTARAccessTime (_ : List Nat) : BlockView := ⟨476, 12⟩

/-- Go 1.27.0 archive/tar/format.go:290. The view shares the header block. -/
def headerSTARChangeTime (_ : List Nat) : BlockView := ⟨488, 12⟩

/-- Go 1.27.0 archive/tar/format.go:291. The view shares the header block. -/
def headerSTARTrailer (_ : List Nat) : BlockView := ⟨508, 4⟩

theorem headerSTARV7_span (bytes : List Nat) : headerSTARV7 bytes = ⟨0, 512⟩ := rfl
theorem headerSTARMagic_span (bytes : List Nat) : headerSTARMagic bytes = ⟨257, 6⟩ := rfl
theorem headerSTARVersion_span (bytes : List Nat) : headerSTARVersion bytes = ⟨263, 2⟩ := rfl
theorem headerSTARUserName_span (bytes : List Nat) : headerSTARUserName bytes = ⟨265, 32⟩ := rfl
theorem headerSTARGroupName_span (bytes : List Nat) : headerSTARGroupName bytes = ⟨297, 32⟩ := rfl
theorem headerSTARDevMajor_span (bytes : List Nat) : headerSTARDevMajor bytes = ⟨329, 8⟩ := rfl
theorem headerSTARDevMinor_span (bytes : List Nat) : headerSTARDevMinor bytes = ⟨337, 8⟩ := rfl
theorem headerSTARPrefix_span (bytes : List Nat) : headerSTARPrefix bytes = ⟨345, 131⟩ := rfl
theorem headerSTARAccessTime_span (bytes : List Nat) : headerSTARAccessTime bytes = ⟨476, 12⟩ := rfl
theorem headerSTARChangeTime_span (bytes : List Nat) : headerSTARChangeTime bytes = ⟨488, 12⟩ := rfl
theorem headerSTARTrailer_span (bytes : List Nat) : headerSTARTrailer bytes = ⟨508, 4⟩ := rfl

end GoLean.Archive.Tar
