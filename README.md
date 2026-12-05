# Vaniterator

Offline vanity `bc1q…` (native SegWit) address miner. Pure Go, no cgo, no network in the mining path — private keys never leave the machine.

## Quick start

```sh
./build.sh
./run.sh --arglist dead,beef --out-echo            # first match to stdout
./run.sh --argfile words.txt --out-fs --bip39      # search + append results
./run.sh --mine --out-fs                           # mint continuously
```

## Modes (exactly one)

| Flag | Meaning |
|---|---|
| `--mine` | emit every minted address |
| `--arglist a,b,c` | comma-delimited substrings to match |
| `--argfile path` | file, one substring per line |

## Outputs (at least one)

- `--out-echo` — results to stdout
- `--out-fs` — append to `result.txt` (rotates at ~100 MB)

## Other flags

- `--bip39` — emit a recoverable BIP39 mnemonic instead of raw hex
- `--gap N` — addresses per mnemonic in bip39 mode (default 50)
- `--sequence N` — match N phrases concatenated in a row (default 1)
- `--occurrence any|begin|end` — where the match must sit (default any)
- `--luckystrike` — exit after the first match
- `--workers N` — default `NumCPU-1`

## Output format

```
{address}:{hex};                 # hex mode
{address}:{index}:{mnemonic};     # --bip39 mode
```

Results go to stdout only with `--out-echo`. All logs, progress, warnings and errors go to stderr.

## Recovering a key

```sh
./run.sh recover --mnemonic "guard mixture drift jewel chair west online field age unit plate foot" --index 7
# -> bc1q...:7:<wif>
```

Import the WIF into Electrum or Sparrow to claim the exact key for that mnemonic + index.

## How keys are derived

- **Hex (default):** 32 random bytes → secp256k1 privkey → P2WPKH bech32.
- **`--bip39`:** 128-bit entropy → 12-word mnemonic → seed → `m/84'/0'/0'/0/{i}` for `i ∈ [0, gap)`. PBKDF2 cost is amortized across `--gap` addresses per mnemonic, so bip39 mode stays fast.

## Shutdown

SIGINT/SIGTERM → workers finish the current attempt, sinks flush and close, exit code 130.
