# Redis adapter

Implement the public dialogue.Store contract. Use an atomic WATCH transaction for
revision changes; do not perform unconditional read-modify-write.
Validate using the isolated local Unix-socket integration tests.
