import GoLean.Archive.Tar.BlockViews

namespace GoLean.Archive.Tar

/-- Go 1.27.0 archive/tar/format.go:295. The view shares the header block. -/
def headerUSTARV7 (_ : List Nat) : BlockView := ⟨0, 512⟩

/-- Go 1.27.0 archive/tar/format.go:296. The view shares the header block. -/
def headerUSTARMagic (_ : List Nat) : BlockView := ⟨257, 6⟩

/-- Go 1.27.0 archive/tar/format.go:297. The view shares the header block. -/
def headerUSTARVersion (_ : List Nat) : BlockView := ⟨263, 2⟩

/-- Go 1.27.0 archive/tar/format.go:298. The view shares the header block. -/
def headerUSTARUserName (_ : List Nat) : BlockView := ⟨265, 32⟩

/-- Go 1.27.0 archive/tar/format.go:299. The view shares the header block. -/
def headerUSTARGroupName (_ : List Nat) : BlockView := ⟨297, 32⟩

/-- Go 1.27.0 archive/tar/format.go:300. The view shares the header block. -/
def headerUSTARDevMajor (_ : List Nat) : BlockView := ⟨329, 8⟩

/-- Go 1.27.0 archive/tar/format.go:301. The view shares the header block. -/
def headerUSTARDevMinor (_ : List Nat) : BlockView := ⟨337, 8⟩

/-- Go 1.27.0 archive/tar/format.go:302. The view shares the header block. -/
def headerUSTARPrefix (_ : List Nat) : BlockView := ⟨345, 155⟩

theorem headerUSTARV7_span (bytes : List Nat) : headerUSTARV7 bytes = ⟨0, 512⟩ := rfl
theorem headerUSTARMagic_span (bytes : List Nat) : headerUSTARMagic bytes = ⟨257, 6⟩ := rfl
theorem headerUSTARVersion_span (bytes : List Nat) : headerUSTARVersion bytes = ⟨263, 2⟩ := rfl
theorem headerUSTARUserName_span (bytes : List Nat) : headerUSTARUserName bytes = ⟨265, 32⟩ := rfl
theorem headerUSTARGroupName_span (bytes : List Nat) : headerUSTARGroupName bytes = ⟨297, 32⟩ := rfl
theorem headerUSTARDevMajor_span (bytes : List Nat) : headerUSTARDevMajor bytes = ⟨329, 8⟩ := rfl
theorem headerUSTARDevMinor_span (bytes : List Nat) : headerUSTARDevMinor bytes = ⟨337, 8⟩ := rfl
theorem headerUSTARPrefix_span (bytes : List Nat) : headerUSTARPrefix bytes = ⟨345, 155⟩ := rfl

end GoLean.Archive.Tar
