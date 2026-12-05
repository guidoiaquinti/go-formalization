import GoLean.Archive.Tar.BlockViews

namespace GoLean.Archive.Tar

/-- Go 1.27.0 archive/tar/format.go:267. The view shares the header block. -/
def headerGNUV7 : BlockView := ⟨0, 512⟩

/-- Go 1.27.0 archive/tar/format.go:268. The view shares the header block. -/
def headerGNUMagic : BlockView := ⟨257, 6⟩

/-- Go 1.27.0 archive/tar/format.go:269. The view shares the header block. -/
def headerGNUVersion : BlockView := ⟨263, 2⟩

/-- Go 1.27.0 archive/tar/format.go:270. The view shares the header block. -/
def headerGNUUserName : BlockView := ⟨265, 32⟩

/-- Go 1.27.0 archive/tar/format.go:271. The view shares the header block. -/
def headerGNUGroupName : BlockView := ⟨297, 32⟩

/-- Go 1.27.0 archive/tar/format.go:272. The view shares the header block. -/
def headerGNUDevMajor : BlockView := ⟨329, 8⟩

/-- Go 1.27.0 archive/tar/format.go:273. The view shares the header block. -/
def headerGNUDevMinor : BlockView := ⟨337, 8⟩

/-- Go 1.27.0 archive/tar/format.go:274. The view shares the header block. -/
def headerGNUAccessTime : BlockView := ⟨345, 12⟩

/-- Go 1.27.0 archive/tar/format.go:275. The view shares the header block. -/
def headerGNUChangeTime : BlockView := ⟨357, 12⟩

/-- Go 1.27.0 archive/tar/format.go:276. The view shares the header block. -/
def headerGNUSparse : BlockView := ⟨386, 97⟩

/-- Go 1.27.0 archive/tar/format.go:277. The view shares the header block. -/
def headerGNURealSize : BlockView := ⟨483, 12⟩

theorem headerGNUV7_span : headerGNUV7 = ⟨0, 512⟩ := rfl
theorem headerGNUMagic_span : headerGNUMagic = ⟨257, 6⟩ := rfl
theorem headerGNUVersion_span : headerGNUVersion = ⟨263, 2⟩ := rfl
theorem headerGNUUserName_span : headerGNUUserName = ⟨265, 32⟩ := rfl
theorem headerGNUGroupName_span : headerGNUGroupName = ⟨297, 32⟩ := rfl
theorem headerGNUDevMajor_span : headerGNUDevMajor = ⟨329, 8⟩ := rfl
theorem headerGNUDevMinor_span : headerGNUDevMinor = ⟨337, 8⟩ := rfl
theorem headerGNUAccessTime_span : headerGNUAccessTime = ⟨345, 12⟩ := rfl
theorem headerGNUChangeTime_span : headerGNUChangeTime = ⟨357, 12⟩ := rfl
theorem headerGNUSparse_span : headerGNUSparse = ⟨386, 97⟩ := rfl
theorem headerGNURealSize_span : headerGNURealSize = ⟨483, 12⟩ := rfl

end GoLean.Archive.Tar
