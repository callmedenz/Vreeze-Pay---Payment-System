Episode 1 ---- //Payment System

==============Hard parts :- 

1. Two hundred transfers at once
2. Twenty retries, one Payment
3. A crash in the middle of Payment
4. Dead letters, replayed              (Dead letters are messages that a system tried to process but failed every time. After a set number of failed attempts, the system gives up and parks them in a special "dead letter queue" (DLQ) so they don't clog up the main pipeline).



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


====================Things we did :-

1. docker compose (postgres, redis, nats)
2. wallet service skeleton (health check, graceful shutdown)



Episode 2 ---- //Designing a double entry ledge (Making our postgres schema strong soo it wont store untill the money is added up fully)

1. Postgres17
2. double entry        (every moment is being recorded 2 times, it tracks from where money came and where it is going), (in every transaction :- total debit = total credit ).
3. golang-migrate
4. constraint triggers
5. int64 money


=============Where does the balance live ?

1. A balance column (wrong way)
2. Derived from entries  (correct way)

============Ledge schema :-                               [ 1 <---- 3 ----> 2 ]

1. accounts (hold moneys)

- id                    uuid pk
- owner_id              uuid  
- name                  txt
- currency              txt
- normal_balance        entry_direction
- createdd_at           timestamp

2. transactions (the journal)

- id                    uuid pk
- description           txt
- created_at            timestamp

3. entries (lines of transactions)

- id                    bigint pk
- trans_id              uuid fk
- acc_id                uuid fk
- direction             entry_direction
- amount                bigint
- currency              txt
- created_at            timestamp


=================Rules of database :-

1. amount > 0
2. direction: debit | credit
3. currency ~ '^[A-Z]{3}$'
4. entry currency = acc currency
5. debits = credit, per transaction
6. append only  


Episode 3 ---- //Type-Safe SQL with sqlc + pgx

1. SQLC                     (write sql, generate type-safe go)
2. Pgx v5 and pgxpool       (a tuned connection pool, a readlines check)
3. The wallet store         (a repo layer, atomic database transactions)
4. Integration tests        (against the real postgres in Docker)


=============Three wats to talk to Postgres using Go :-

1. database/sql by hand 
Good we can use this but we might get some problem's like : 
- coloumn order lives in 2 places
- a typo is found at runtime
- pages of scanning boilerplate 

2. ORM (Object relational mapping)
Slighly better then database/sql by hands but same problem's :
- Hides the sql that actually runs.
- N+1 queries and surpise joins.
- Fights views, triggers and CET'S.

3. SQLC (sqlc is an open-source command-line tool that generates fully type-safe, idiomatic code from SQL queries.)
Way better then above 2 and has advantages from them like :
- You can write real sql. 
- Checked againt the schema when you generate 
- Plain GO: no reflection and magic.

===================How SQLC works :

![alt text](image.png)

=================Why a connection pool ?
A new postgres connection costs a TCP handshake, authentication and a whole backend process.

![](image_1.png)

=============Layers in the wallet service (Each service is talking to one and another directly)

[cmd/wallet] (main: configuration, writting the HTTP server) ----> [wallet.store] (our repo: domain types, errors, datbase transactions) ----> [walletdb.Queires] (generated by sqlc : one method one query) -----> [pgxpool.Pool] (connections: internal/platform/postgres) -----> [PostgreSQL] (the wallet database - constraints have the final word).


# Why a store on the top of generated code? 
-> 1 place where it knows about pgx and database transactions.
-> translate the [pgx.ErrNoRows] into domain errors like [wallet.ErrAccountnotFound]  
-> callers never import the walletdb

# No interface yet?
-> accept interface when a consumer needs them, when you need them. We will add later when needed just for tesing and fake.


===============Posting a transaction atomically 
(All of them entries, or none of them)

[Begin] (pool.Begin(ctx)) ---> [Insert] (the transaction row) ---> [Insert * n] (one per entry) --> [Commit] (deferred trigger runs) ------> Balanced: commited (every row become visible to once)
-------> Not balanced: errors (check_validation: everything gets rolled back)

![](image_2.png)



Episode 4 //Config, Logging and Errors
(Typed configuration, strutured logs with request ID's, a middleware chain and errros that maps cleanly to HTTP)

A middleware chain -> Every request passes through the same layers before it reaches a handler.

![](image_3.png)

  1. A middleware is a function -> it wraps the http.handler and wraps it to the next handler, and runs before and after it.
  2. Order matters -> outermost layer sees the request first and reponse later, the access log must see the 500 that Recover writes.


Configuration from the enviorment -> Every app follows the same build, only the enviorment changes. 

![](image_4.png)

1. Most of them are default in every apps but changes are in enviorments.
2. Everything must run fully once and give us the feedback of the every problem at once. 
3. Parsed and validation on startup, never halfway.
4. type config struct -> everything must be config according to the structure of the program.