# stateactor

stateactor is the shared actor runtime and state machine engine for Lightning
Labs products.

```
go get github.com/lightninglabs/stateactor
```

## Packages

| Package | Contents |
|---|---|
| `actor` | Actor system, typed `Tell`/`Ask` references, mailboxes, receptionist discovery and durable actors with a pluggable `DeliveryStore`. |
| `protofsm` | Generic state machine engine: states process events and emit internal events (fed back into the machine) and outbox events (sent to other actors). |
| `logctx` | Context key for the actor runtime's `btclog` logger. |
| `tlvutil` | TLV stream and decoder helpers used by actor message codecs. |
| `example` | Runnable reference that wires a `protofsm` machine to `actor` services. |

Start with [PROTOFSM_ACTOR_GUIDE.md](PROTOFSM_ACTOR_GUIDE.md), then
[docs/durable_actor_quickstart.md](docs/durable_actor_quickstart.md).

## Persistence

Durable actors persist their mailboxes through the `actor.DeliveryStore` and
`actor.TxAwareDeliveryStore` interfaces. This module ships no SQL
implementation; each product provides one against its own database.

## Logging

The actor runtime attaches its logger to the turn context with
`logctx.ContextWithLogger`. A product that has its own context-logger helper
must make that helper call `logctx`, otherwise handlers read a different
context key and their logs are silently disabled.

## Provenance

`actor` and `protofsm` started from the actor branch of
[lnd](https://github.com/lightningnetwork/lnd) at `dc5d57f2` and have since
diverged. The module was developed as `baselib` inside
[wavelength](https://github.com/lightninglabs/wavelength) and split out with
its history at wavelength `bbe691e4`.

## Development

```
make unit-race
make lint
```

`make lint` runs gofmt, go vet and the `actorblock` analyzer. The analyzer
lives in the separate `tools` module so that importing this library does not
pull in `golang.org/x/tools`. It flags actor turns that can block, such as a
`Future.Await` reachable from `Receive`. Known legacy sites are listed in
`tools/actorblock_baseline.txt`, which may only shrink.
