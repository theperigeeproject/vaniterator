# Session Handoff — Vaniterator

## Purpose
Offline vanity bech32 address miner (Go, CLI). Brute-forces native SegWit `bc1q…` addresses matching substrings, or mints continuously.

## State
DONE + optimized. Built with Go 1.22.2. BIP39 round-trip validated in Electrum.

## Layout
```
main.go     flags, mode dispatch, signal handling, recover subcommand
derive/     entropy → mnemonic → BIP32 → pubkey → bech32, WIF recovery
miner/      worker pool, attempt loop, progress
sink/       stdout writer + rotating file writer
match/      phrase load, sanitize, validate
```

## Key decisions
- Hex mode: 32 random bytes from crypto/rand → secp256k1 privkey → P2WPKH bech32.
- bip39 mode: 128-bit entropy → 12-word mnemonic → seed → m/84'/0'/0'/0/{i} for i in [0, gap). `--gap` default 50 amortizes PBKDF2 across addresses → big speed win.
- Output format: hex `{address}:{hex};`, bip39 `{address}:{index}:{mnemonic};`.
- `recover --mnemonic <phrase> --index <idx>` emits `{address}:{index}:{wif}` for importing a single key.
- Rotation at ~100MB tracked by byte count, mutex covers write+rotate.
- Exit 130 on signal, 0 on luckystrike hit.

## Tracker
issue 0001029E (DONE), tasklist 0001029F (DONE).

## Git
branch `edge`, pushed to origin. build.sh + run.sh present.

## TODO
- Rebuild + smoke test after the bip39-gap optimization (`./build.sh`).
