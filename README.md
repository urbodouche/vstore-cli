# vstore-cli

A small file-backed vector store for Go. It keeps vectors in one JSON file,
validates dimensions, and ranks entries by cosine similarity.

## Quick start

Install the CLI:

```sh
go install github.com/urbodouche/vstore-cli@latest
```

Create two vectors:

```sh
printf '[0.9, 0.1, 0.0]\n' > alpha.json
printf '[0.0, 1.0, 0.0]\n' > beta.json
```

Store them and run a search:

```sh
vstore -db vectors.json put alpha alpha.json
vstore -db vectors.json put beta beta.json
printf '[1.0, 0.0, 0.0]\n' > query.json
vstore -db vectors.json search -k 2 query.json
```

Example output:

```json
[
  {
    "id": "alpha",
    "score": 0.9938837346736187
  },
  {
    "id": "beta",
    "score": 0
  }
]
```

## Commands

| Command | Purpose |
| --- | --- |
| `put <id> <vector.json>` | Add or replace a vector. |
| `search -k N <query.json>` | Rank the closest vectors. |

The global `-db` flag selects the store file. The default is `vectors.json`.

## How it works

Vectors are JSON arrays of finite numbers. The first write fixes the store
dimension; later writes with a different length are rejected. Search computes
cosine similarity for every entry, sorts by score, and breaks ties by id.
Zero-length vectors are not accepted. A zero-norm vector has score 0.

## Development

Run the tests and vet checks:

```sh
go test ./...
go vet ./...
```

The store writes through a temporary file and renames it into place, so an
interrupted write does not leave a partial JSON document.

## Limits

This is an exact in-memory scan for small collections. It does not build an
index, support concurrent writers, or store metadata beyond id and vector.
