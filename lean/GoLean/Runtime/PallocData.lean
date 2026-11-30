import GoLean.Runtime.PageBits

namespace GoLean.Runtime.PallocData

open GoLean.Runtime.PageBits (Bitmap setRange clearRange setAll clearAll)

structure Data where
  allocated : Bitmap
  scavenged : Bitmap

def allocRange (state : Data) (index count : Nat) : Data :=
  ⟨setRange state.allocated index count, clearRange state.scavenged index count⟩

def allocAll (state : Data) : Data :=
  ⟨setAll state.allocated, clearAll state.scavenged⟩

theorem allocRange_cross :
    allocRange ⟨[0, 0], [0x8000000000000000, 3]⟩ 63 2 =
      ⟨[0x8000000000000000, 1], [0, 2]⟩ := rfl

theorem allocAll_clears (state : Data) :
    (allocAll state).scavenged = clearAll state.scavenged := rfl

end GoLean.Runtime.PallocData
