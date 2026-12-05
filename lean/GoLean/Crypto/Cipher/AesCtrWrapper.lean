namespace GoLean.Crypto.Cipher

/-- Go 1.27.0 crypto/cipher/ctr.go:66–73. The callback represents the
internal CTR method and its observable effects on buffers and stream state. -/
def aesCtrWrapperXORKeyStream (delegate : σ → δ → α → β)
    (stream : σ) (dst : δ) (src : α) : β :=
  delegate stream dst src

theorem aesCtrWrapperXORKeyStream_forwards (delegate : σ → δ → α → β)
    (stream : σ) (dst : δ) (src : α) :
    aesCtrWrapperXORKeyStream delegate stream dst src = delegate stream dst src := rfl

end GoLean.Crypto.Cipher
