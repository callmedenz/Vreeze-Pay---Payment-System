//Payment System

==============Hard parts :- 

1. Two hundred transfers at once
2. Twenty retries, one Payment
3. A crash in the middle of Payment
4. Dead letters, replayed              #Dead letters are messages that a system tried to process but failed every time. After a set number of failed attempts, the system gives up and parks them in a special "dead letter queue" (DLQ) so they don't clog up the main pipeline.



==============What are we building :-

Clients - Api Gateaway (REST, JWT auth, Rate limiting) - Auth service (user, JWT, refresh tokens)         - Postgres (1 database per service)
                                                       - Wallet service (double entry, balances)          - Postgres (1 database)
                                                       - Transfer service (sages, idempotency keys)       - Redis (rate limiting. idempotency cache), NATS Jetstream (events, outbox pattern)
                                                       - Notification (consumers events)                  - NATS Jetstream (events, outbox pattern)



=============== 5 rules of money :-

1. money is integer (store cents as int64, plus a currency code : never a float)
2. money is never created or destroyed (record every movement twice, balance a derived, never overwritten)
3. every requst can arrive twice (idempotency key : a retry replays the ans, never the payment)
4. concurrent request cant overspend (lock the rows, always in the same order)
5. a crash can happen b/w any 2 lines of code (sage that resume : a transactional outbox, idempotency consumers)



=================Tech stack :-

1. Go - Coding
2. gRPC - remote procedure call (communication between distributed systems, particularly microservices)
3. Postgres - database
4. Redis - rate limiting, idempotency cache
5. NATS Jetstream - durable steams of events
6. Open telemetry - traces of every heap
7. Jaeger - explore the traces
8. promethus - metrics
9. grafana - dashboards
10. Docker - container
11. github actions - pipelines CI
12. K6 - load tests
13. kubernetes - deploys 

NO framework and ORM 