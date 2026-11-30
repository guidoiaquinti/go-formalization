import GoLean.Crypto.Cipher.RandomNonceOverhead

open GoLean.Crypto.Cipher

def main : List String → IO Unit
  | [] => IO.println randomNonceOverhead
  | ["nonce-size"] => IO.println randomNonceSize
  | _ => throw (IO.userError "expected no arguments or nonce-size")
