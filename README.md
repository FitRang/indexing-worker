## Indexing Worker
---
Indexing Worker listens to kafka topic of profile change emitted by profile serivce.
On event it sends the new profile to Elastic Search to be indexed.
