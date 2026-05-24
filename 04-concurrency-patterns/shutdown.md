# Shutdown checklist

- Give each pipeline stage a context and exit when cancellation is signaled.
- Have the sender close each output channel after its workers finish.
- Drain or cancel downstream consumers before waiting for upstream producers.
- Bound worker counts and buffers to control backpressure.
- Run the race detector when changing shared state.
