# fixgen-cli

A small Go CLI for generating repeatable JSON fixtures from a schema. It is aimed at RPC test suites that need many request payloads with realistic shapes but do not care about exact values.

## Quick start

```sh
go run . schema.json --count 20 --seed 9
```

The command reads one schema file and prints a JSON array. The same schema and seed produce the same records on the same Go runtime.

Create `schema.json`:

```json
{
  "name": "rpc_request",
  "fields": [
    {"name": "jsonrpc", "type": "literal", "value": "2.0"},
    {"name": "id", "type": "int", "min": 1, "max": 9999},
    {"name": "method", "type": "choice", "values": ["eth_call", "eth_getBalance", "net_version"]},
    {"name": "params", "type": "array", "item_type": "hex", "min": 1, "max": 3},
    {"name": "trace", "type": "uuid"}
  ]
}
```

Sample output with two records:

```json
[
  {
    "id": 4812,
    "jsonrpc": "2.0",
    "method": "eth_getBalance",
    "params": ["0x5f3a91c2"],
    "trace": "d1a4b2c3-8e7f-4a61-9b2d-6c0f1e2a3b4c"
  },
  {
    "id": 27,
    "jsonrpc": "2.0",
    "method": "eth_call",
    "params": ["0x9a0b1c2d", "0x3e4f5a6b"],
    "trace": "f0e1d2c3-b4a5-4968-8776-5a4b3c2d1e0f"
  }
]
```

## Schema reference

| Key | Used by | Notes |
| --- | --- | --- |
| `name` | schema | Required label for the fixture set. |
| `fields` | schema | Required list of field objects. |
| `name` | field | Required and unique inside one schema. |
| `type` | field | One of `string`, `int`, `bool`, `choice`, `literal`, `hex`, `uuid`, `array`. |
| `min`, `max` | int, array, hex | Bounds for integers, array length, or hex characters. |
| `values` | choice | Non-empty list of allowed strings. |
| `value` | literal | Fixed string copied into every record. |
| `item_type` | array | Scalar type used for array items. |

## How it works

The CLI loads and validates the schema, creates a `math/rand` source from `--seed`, and fills each field in schema order. `encoding/json` writes the final array with stable object keys. Keep the seed in test config so reruns compare equal fixture sets.

## Tests

```sh
go test ./...
```

The tests cover schema validation, field generation, deterministic output, and argument reordering.

## Limits

Schemas describe flat records only. There are no nested objects, cross-field links, or custom generators yet. Hex output is limited to 64 characters per value.
