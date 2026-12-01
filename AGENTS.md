# stateactor

## Purpose

Foundational infrastructure providing the actor framework (`actor`) and
the protofsm state machine engine (`protofsm`) that all domain packages
build on.

## Sub-Packages

### actor
- `ActorSystem` — Central manager owning actors, receptionist discovery, DLO, graceful shutdown.
- `Actor[M, R]` — Concrete actor with mailbox, behavior, and lifecycle.
- `ActorRef[M, R]` — Lightweight shareable reference for Tell (fire-and-forget) and Ask (request-response).
- `ActorBehavior[M, R]` — Strategy interface defining how an actor processes messages.
- `ServiceKey[M, R]` — Type-safe identifier for actor registration and discovery.
- `Future[T]` — Eventual result of Ask operations.
- `Probe` — Bounded, behavior-free receive-loop health check for a local
  channel-mailbox actor; returns the completed-turn counter for liveness.

### protofsm
- `StateMachine[InternalEvent, OutboxEvent, Env]` — Core FSM executor processing events and emitting outbox.
- `State[InternalEvent, OutboxEvent, Env]` — Abstract state with ProcessEvent and IsTerminal.
- `StateTransition[InternalEvent, OutboxEvent, Env]` — Next state + emitted events from a transition.
- `EmittedEvent[InternalEvent, OutboxEvent]` — Internal events (recursive) + outbox events (external).

### example
- Runnable reference wiring a `protofsm` state machine to `actor` services;
  not used by production code. See `example/CLAUDE.md`.

### logctx
- `ContextWithLogger` / `LoggerFromContext` — Context key for the btclog
  logger. The actor runtime attaches its logger here; consumers with their own
  context-logger helpers must delegate to this package so both sides share
  one key.

### tlvutil
- TLV stream, outpoint and exact-decoder helpers used by actor message codecs.

## Relationships

- **Depends on**: the `lnd/tlv`, `lnd/fn/v2` and `lnd/clock` submodules only. It
  does not require the lnd main module.
- **Depended on by**: product repositories such as wavelength. The SQL
  `DeliveryStore` used by durable actors lives in the consumer, not here.

## Invariants

- Every actor message must embed `BaseMessage` to satisfy the sealed `Message` interface.
- Actors registered with system are auto-stopped on `system.Shutdown()`.
- `DurableMailbox.Send` preserves the sender's DB transaction in the context. Same-DB actors share the tx for atomic enqueue via `ExecTx` joining.
- Protofsm processes events iteratively; internal events loop until exhausted before returning.
- `EmittedEvent` separates internal events (routed back to FSM) from outbox events (dispatched externally).

## Deep Docs

- [actor/README.md](actor/README.md) — Actor framework concepts and class diagram.
- [docs/durable_actor_architecture.md](docs/durable_actor_architecture.md) — Durable actor internals.
- [docs/durable_actor_quickstart.md](docs/durable_actor_quickstart.md) — Developer migration guide.
