# Architecture Notes

The service follows domain/application/transport/repository/infrastructure/worker/observability boundaries. Domain packages have no HTTP or storage imports. Dataset bytes are addressed by SHA-256 and object reads are range-aware. Job updates use optimistic versions; workers only process bounded chunks and honor cancellation.

## State machine

```mermaid
stateDiagram-v2
 planned --> running
 running --> succeeded
 running --> failed
 planned --> cancelled
 running --> cancelled
```

## SLO and capacity

The in-memory reference targets 100 requests/s and p95 under 200ms for metadata operations. TIFF input is capped at 512MiB, dimensions at 2^32 and IFD entries at 4096. Production sizing should allocate one worker per CPU core with an object-store bandwidth budget and queue depth alarm.

## Threat model and recovery

Malformed TIFF offsets, decompression bombs, vertex explosions and oversized windows are rejected before allocation. Logs exclude raster payloads. A production adapter must persist content digests, checkpoints and audit hash chains, replicate objects, and rehearse restoring a job from its last committed chunk.
