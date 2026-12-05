# Vaniterator

Offline vanity bech32 (`bc1q…`) address miner. Pure Go, no cgo, no network in the mining path. Private keys never leave the machine.

## Build

```
go mod tidy
go build -o vaniterator .
```

## Usage

```
vaniterator --arglist dead,beef --out-echo
vaniterator --argfile words.txt --out-fs --bip39 --luckystrike
vaniterator --mine --out-fs --workers 8
```

Modes (exactly one): `--mine`, `--arglist a,b,c`, `--argfile path`.
Outputs (at least one): `--out-echo`, `--out-fs`.
Other: `--bip39`, `--luckystrike`, `--workers N` (default `NumCPU-1`).

## Output format

```
{address}:{priv};
```

`{priv}` is hex by default, BIP39 mnemonic with `--bip39`. Results go to stdout only with `--out-echo`; all logs/progress go to stderr.

## File sink

Appends to `result.txt`, rotating to `result_{unix}.txt` at ~100 MB. Mutex-synchronized.

## Key derivation

- **Hex (default):** 32 random bytes → privkey → pubkey → P2WPKH bech32.
- **`--bip39`:** 128-bit entropy → 12-word mnemonic → PBKDF2 seed → `m/84'/0'/0'/0/0` → pubkey → P2WPKH bech32. Roughly two orders of magnitude slower per attempt (accepted).

## Shutdown

SIGINT/SIGTERM → workers finish current attempt, sinks flush/close, exit 130.

## Validation round-trip

Take a `--bip39` result, import `{address}:{mnemonic}` into Sparrow/Electrum, confirm it resolves to the same address.
