<p align="center"><img src="https://raw.githubusercontent.com/go-part-gen/brand/refs/heads/main/png/color/go-part-gen.png" alt="go-partition-generator logo" width="256" height="256"></p>

# Go Partition Generator CLI (`go-part-gen`)

`go-part-gen` is a Go rewrite of the [original command-line tool by Espressif](https://docs.espressif.com/projects/esp-idf/en/stable/esp32/api-reference/storage/nvs_partition_gen.html) to generate **NVS (Non-Volatile Storage)** flash partitions from a simple CSV description. It can produce partitions in plaintext and AES-XTS **encrypted** partitions. It can also **decrypt** a given partition, and it can generate the encryption **keys** including HMAC-based key-protection schemes to encrypt plaintext partition.

The reason behind this rewrite was to make it simpler to create a Terraform Provider to generate and create such partition in a CI/CD pipeline context.

## Features

- Supports **primitive types** (`u8`/`i8`/`u16`/`i16`/`u32`/`i32`/`u64`/`i64`), **strings**, and **binary data** (inline `binary`, `base64`, `hex2bin`, or loaded from a `file`).
- **Namespaces** to group entries.
- **Version 1 and Version 2** multipage blob support.
    - V1 allows blobs up to 1984 bytes.
    - V2 allows larger blobs across multiple pages, up to 4000 bytes.
- **AES-XTS** encryption with two key-protection schemes:
  - Default scheme based on **Flash Encryption**.
  - Optional scheme based on the **HMAC** peripheral (`--key_protect_hmac`).

## Requirements

- **Go 1.26+**

## Installation

From the repository root:

```shell
# Build the binary
go build -o go-part-gen .

# Or run it directly without building
go run . --help
```

## Quick start

1. Create a CSV file describing the partition (see [CSV format](#csv-format)).
2. Generate a partition:

```shell
go-part-gen generate input.csv output.bin 4096
```

The partition size must be a multiple of **4096** bytes, and the output file must have a `.bin` extension.

## Main commands

- **`generate`** — build a plain NVS partition from a CSV file.
- **`generate-key`** — generate the AES-XTS encryption keys (Flash Encryption or HMAC-based protection).
- **`encrypt`** — build an AES-XTS encrypted NVS partition from a CSV file.
- **`decrypt`** — revert to the plaintext partition from an encrypted one by using its keys.

## Command details

### `generate` — generate a plain NVS partition

```
go-part-gen generate [--version {1,2}] [--outdir OUTDIR] input output size
```

| Argument / flag | Description |
| --- | --- |
| `input` | Path to the CSV file to parse. |
| `output` | Path to the output NVS binary file (`.bin`). |
| `size` | Size of the NVS partition in bytes (multiple of 4096). |
| `--version` | Multipage blob version: `1` (disabled, default off) or `2` (enabled, **default**). |
| `--outdir` | Directory in which to write the output (default `.`). |

### `generate-key` — generate encryption keys

```
go-part-gen generate-key [--keyfile KEYFILE] [--outdir OUTDIR] [--key_protect_hmac] [--kp_hmac_keygen] [--kp_hmac_keyfile FILE] [--kp_hmac_inputkey FILE]
```

| Flag | Description |
| --- | --- |
| `--keyfile` | Path to the output encryption keys file (default `keys-<timestamp>.bin`). |
| `--outdir` | Directory for the output (default `.`). |
| `--key_protect_hmac` | Use the HMAC-based key-protection scheme instead of Flash Encryption. |
| `--kp_hmac_keygen` | Generate the HMAC key (required with `--key_protect_hmac` unless an input key is supplied). |
| `--kp_hmac_keyfile` | Path to the output HMAC key file (default `hmac.bin`). |
| `--kp_hmac_inputkey` | File containing the HMAC key to derive the NVS keys from. |

### `encrypt` — generate an encrypted NVS partition

```
go-part-gen encrypt [--version {1,2}] [--keygen | --inputkey FILE] [--keyfile FILE] [--outdir OUTDIR] input output size
```

| Argument / flag | Description |
| --- | --- |
| `input` | Path to the CSV file to parse. |
| `output` | Path to the output encrypted NVS binary file (`.bin`). |
| `size` | Size of the NVS partition in bytes (multiple of 4096). |
| `--version` | Multipage blob version `1` or `2` (default `2`). |
| `--keygen` | Generate a new key for encryption. |
| `--inputkey` | File containing the key to encrypt with (`.bin`). Mutually exclusive with `--keygen`. |
| `--keyfile` | Path to the output encryption keys file (ignored if `--inputkey` is given). |
| `--outdir` | Directory for the output (default `.`). |
| `--key_protect_hmac` | Same HMAC scheme flags as `generate-key`. |

You must provide exactly one of `--keygen` or `--inputkey`.

### `decrypt` — decrypt an NVS partition

```
go-part-gen decrypt [--outdir OUTDIR] input key output
```

| Argument / flag | Description |
| --- | --- |
| `input` | Path to the encrypted NVS partition file (`.bin`). |
| `key` | Path to the file containing the decryption keys. |
| `output` | Path to the output decrypted binary file. |
| `--outdir` | Directory for the output (default `.`). |

## CSV format

The input file is a CSV with a **required header row** and one value per row:

```
key,type,encoding,value
```

- The **first row** must be the header `key,type,encoding,value`.
- The **first entry** must be a `namespace` row.
- Keys must be **15 characters or fewer**.
- Lines beginning with `#` are treated as comments and skipped.

### Types (`type`)

| Type | Meaning |
| --- | --- |
| `namespace` | Starts a new namespace. `encoding` and `value` must be empty. |
| `data` | An inline value (see encodings below). |
| `file` | The value is a **path to a file** whose contents are stored. |

### Encodings (`encoding`)

| Encoding | Used by | Description |
| --- | --- | --- |
| `u8` `i8` `u16` `i16` `u32` `i32` `u64` `i64` | `data` | Fixed-size signed/unsigned integers. |
| `string` | `data`, `file` | Text value / text file. |
| `hex2bin` | `data`, `file` | Hex string / hex-encoded file → binary. |
| `base64` | `data`, `file` | Base64 string / base64-encoded file → binary. |
| `binary` | `data`, `file` | Raw binary value / raw binary file. |

### Example

```csv
key,type,encoding,value
ns1,namespace,,
entry01,data,i8,127
entry02,data,i8,-128
entry03,data,u8,255
entry04,data,i16,32767
entry06,data,i16,-32768
entry05,data,u16,65535
entry06,data,i32,2147483647
entry07,data,i32,-2147483648
entry08,data,u32,4294967295
entry09,data,i64,9223372036854775807
entry10,data,i64,-9223372036854775808
entry11,data,u64,18446744073709551615
ns2,namespace,,
entry01,data,string,Hello
entry02,data,binary,World
entry03,data,base64,SGVsbG8gV29ybGQ=
entry04,data,hex2bin,48656c6c6f20576f726c64
ns3,namespace,,
entry01,file,string,testdata/file.txt
entry02,file,binary,testdata/file.bin
entry03,file,base64,testdata/file.b64
entry04,file,hex2bin,testdata/file.hex
ns4,namespace,,
entry01,file,string,testdata/medium.txt
entry02,file,binary,testdata/medium.txt
entry03,file,binary,testdata/medium.txt
```

## License

See the [LICENSE](LICENSE) file for details.

