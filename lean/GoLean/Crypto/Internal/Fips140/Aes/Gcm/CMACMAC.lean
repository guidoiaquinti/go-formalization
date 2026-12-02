import Init.Data.BitVec.Basic

namespace GoLean.Crypto.Internal.Fips140.Aes.Gcm

abbrev CMACBytes := List (BitVec 8)
abbrev CMACEncrypt := CMACBytes → Option CMACBytes

private def xorBytes (a b : CMACBytes) : CMACBytes := List.zipWith (· ^^^ ·) a b

private def padded (m : CMACBytes) : CMACBytes :=
  (m ++ [0x80] ++ List.replicate 16 0).take 16

private def cmacLoop (encrypt : CMACEncrypt) (k1 k2 : CMACBytes) :
    Nat → CMACBytes → CMACBytes → Option CMACBytes
  | 0, _, _ => none
  | fuel + 1, x, m =>
    if m.length < 16 then encrypt (xorBytes (xorBytes x (padded m)) k2)
    else
      let mixed := xorBytes x (m.take 16)
      if m.length = 16 then encrypt (xorBytes mixed k1)
      else do
        let next ← encrypt mixed
        cmacLoop encrypt k1 k2 fuel next (m.drop 16)

/-- Go 1.27.0 crypto/internal/fips140/aes/gcm/cmac.go:40–68.
Models the block processing for a nonnil receiver, with encryption supplied
by the caller. A full input consumes a fuel unit for each encryption. -/
def cmacMAC (encrypt : CMACEncrypt) (k1 k2 message : CMACBytes) : Option CMACBytes :=
  cmacLoop encrypt k1 k2 (message.length / 16 + 1) (List.replicate 16 0) message

theorem cmacMAC_empty (encrypt : CMACEncrypt) (k1 k2 : CMACBytes) :
    cmacMAC encrypt k1 k2 [] =
      encrypt (xorBytes (0x80 :: List.replicate 15 0) k2) := rfl

theorem cmacMAC_complete (encrypt : CMACEncrypt) (k1 k2 message : CMACBytes)
    (complete : message.length = 16) :
    cmacMAC encrypt k1 k2 message =
      encrypt (xorBytes (xorBytes (List.replicate 16 0) message) k1) := by
  simp [cmacMAC, complete, cmacLoop, List.take_of_length_le (Nat.le_of_eq complete)]

end GoLean.Crypto.Internal.Fips140.Aes.Gcm
