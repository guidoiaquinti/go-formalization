import GoLean.Archive.Tar.BlockViews

namespace GoLean.Archive.Tar

/-- Go 1.27.0 archive/tar/format.go:255. The view shares the header block. -/
def headerV7Name (_ : List Nat) : BlockView := ⟨0, 100⟩

/-- Go 1.27.0 archive/tar/format.go:256. The view shares the header block. -/
def headerV7Mode (_ : List Nat) : BlockView := ⟨100, 8⟩

/-- Go 1.27.0 archive/tar/format.go:257. The view shares the header block. -/
def headerV7Uid (_ : List Nat) : BlockView := ⟨108, 8⟩

/-- Go 1.27.0 archive/tar/format.go:258. The view shares the header block. -/
def headerV7Gid (_ : List Nat) : BlockView := ⟨116, 8⟩

/-- Go 1.27.0 archive/tar/format.go:259. The view shares the header block. -/
def headerV7Size (_ : List Nat) : BlockView := ⟨124, 12⟩

/-- Go 1.27.0 archive/tar/format.go:260. The view shares the header block. -/
def headerV7ModTime (_ : List Nat) : BlockView := ⟨136, 12⟩

/-- Go 1.27.0 archive/tar/format.go:261. The view shares the header block. -/
def headerV7Chksum (_ : List Nat) : BlockView := ⟨148, 8⟩

/-- Go 1.27.0 archive/tar/format.go:262. The view shares the header block. -/
def headerV7TypeFlag (_ : List Nat) : BlockView := ⟨156, 1⟩

/-- Go 1.27.0 archive/tar/format.go:263. The view shares the header block. -/
def headerV7LinkName (_ : List Nat) : BlockView := ⟨157, 100⟩

theorem headerV7Name_span (bytes : List Nat) : headerV7Name bytes = ⟨0, 100⟩ := rfl
theorem headerV7Mode_span (bytes : List Nat) : headerV7Mode bytes = ⟨100, 8⟩ := rfl
theorem headerV7Uid_span (bytes : List Nat) : headerV7Uid bytes = ⟨108, 8⟩ := rfl
theorem headerV7Gid_span (bytes : List Nat) : headerV7Gid bytes = ⟨116, 8⟩ := rfl
theorem headerV7Size_span (bytes : List Nat) : headerV7Size bytes = ⟨124, 12⟩ := rfl
theorem headerV7ModTime_span (bytes : List Nat) : headerV7ModTime bytes = ⟨136, 12⟩ := rfl
theorem headerV7Chksum_span (bytes : List Nat) : headerV7Chksum bytes = ⟨148, 8⟩ := rfl
theorem headerV7TypeFlag_span (bytes : List Nat) : headerV7TypeFlag bytes = ⟨156, 1⟩ := rfl
theorem headerV7LinkName_span (bytes : List Nat) : headerV7LinkName bytes = ⟨157, 100⟩ := rfl

end GoLean.Archive.Tar
