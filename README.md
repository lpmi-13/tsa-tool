# tsa-tool

A learning harness for practicing Brendan Gregg's **Thread State Analysis
(TSA) Method** on a live Linux system. Sits alongside `use-tool` (USE method),
`workload-tool` (workload characterization), and `flame-tool` (flame graphs).

This repository currently contains a planning document and a compiling
skeleton. See [`PLAN.md`](./PLAN.md) for the design.

## Status

Skeleton only. The `executing` state is partially fleshed out as a reference;
the other five states (`runnable`, `anon-paging`, `sleeping`, `lock`, `idle`)
are stubs with TODOs.

## Build

```sh
go build ./...
```

## Run

```sh
tsa-tool list
tsa-tool guide executing
tsa-tool sample --pid <PID>     # not yet implemented
tsa-tool commands               # state reference
```
