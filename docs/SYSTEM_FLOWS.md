# Diagram Alur Sistem & Rekonsiliasi Kegagalan

## Repositori: bridge-care/workspace

Dokumen ini memodelkan interaksi end-to-end sistem Bridge Care, mencakup mitigasi kegagalan, pembatalan terdistribusi, dan alur pemulihan konsistensi data.

### 1. Alur Booking Paramedis: Mitigasi Double-Booking & Late-Webhook Refund

```text
PATIENT              BACKEND API           REDIS CLUSTER        POSTGRESQL         MIDTRANS GATEWAY      REFUND WORKER
   |                      |                      |                   |                    |                    |
   |-- 1. Req Booking --->|                      |                   |                    |                    |
   |   (provider, slot)   |-- 2. SETNX lock ---->|                   |                    |                    |
   |                      |      (TTL 900s)      |                   |                    |                    |
   |                      |                      |                   |                    |                    |
   |                      |<- 3a. Lock REJECTED -|                   |                    |                    |
   |<- 4a. 409 Conflict --|   (Slot Locked)      |                   |                    |                    |
   |                      |                      |                   |                    |                    |
   |                      |<- 3b. Lock OK -------|                   |                    |                    |
   |                      |-- 4b. Insert Booking ------------------->|                    |                    |
   |                      |       (PENDING_PAYMENT)                  |                    |                    |
   |                      |-- 5. Create Transaction ------------------------------------->|                    |
   |                      |<- 6. Return Snap Token ---------------------------------------|                    |
   |<- 7. 201 Created ----|                      |                   |                    |                    |
   |   (Snap Token)       |                      |                   |                    |                    |
   |                      |                      |                   |                    |                    |
   |                      |   [ KASUS A: PEMBAYARAN NORMAL ]         |                    |                    |
   |                      |                      |                   |                    |                    |
   |                      |<- 8. Webhook Settlement --------------------------------------|                    |
   |                      |-- 9. Check Mutex Lock (order_id) ------->|                    |                    |
   |                      |-- 10. Verify Hash & Gross Amount         |                    |                    |
   |                      |-- 11. UPDATE Booking Status ------------>|                    |                    |
   |                      |       (CONFIRMED via Exclusion Guard)    |                    |                    |
   |                      |-- 12. DEL Soft Lock ->|                  |                    |                    |
   |                      |-- 13. 200 OK Response --------------------------------------->|                    |
   |                      |                      |                   |                    |                    |
   |                      |   [ KASUS B: LATE WEBHOOK / SLOT EXPIRED / DIAMBIL ORANG ]                         |
   |                      |                      |                   |                    |                    |
   |                      |      [ TTL 900s Habis, Lock Redis Hilang, User Lain Booking Slot ]                 |
   |                      |<- 14. Webhook Late Settlement --------------------------------|                    |
   |                      |-- 15. Check Webhook Idempotency -------->|                    |                    |
   |                      |-- 16. Verify Hash & Gross Amount         |                    |                    |
   |                      |-- 17. UPDATE to CONFIRMED -------------->|                    |                    |
   |                      |       (Violates Exclusion Constraint!)   |                    |                    |
   |                      |<- 18. DB Error: GIST Exclusion Exclude --|                    |                    |
   |                      |-- 19. UPDATE Booking Status ------------>|                    |                    |
   |                      |       (REQUIRES_REFUND)                  |                    |                    |
   |                      |-- 20. Insert Compensation Ledger ------->|                    |                    |
   |                      |-- 21. 200 OK (Ack Webhook) ----------------------------------->|                    |
   |                      |                      |                   |                    |                    |
   |                      |                      |                   |-- 22. Poll Jobs -->|                    |
   |                      |                      |                   |   (REQUIRES_REFUND)|                    |
   |                      |                      |                   |                    |-- 23. Direct Refund|
   |                      |                      |                   |                    |       Call API --->|
   |                      |                      |                   |<-- 24. Record -----|                    |
   |                      |                      |                   |    Ledger (CREDIT) |                    |
```

### 2. Alur Telekonsultasi: Secure WS Handshake, Pub/Sub, & Server-Side Timeout

```text
CLIENT (WEB APP)           BACKEND POD 1        BACKEND POD 2       REDIS (PUB/SUB + K-V)      DATABASE / WORKER
   |                             |                    |                      |                        |
   |-- 1. POST /ws-ticket ------>|                    |                      |                        |
   |   (Bearer JWT Token)        |-- 2. Validate Session Access ------------>|                        |
   |                             |-- 3. SET ticket:ws:{hash} --------------->|                        |
   |                             |      (TTL 30s, payload data)              |                        |
   |<- 4. Return Ticket Hash ----|                    |                      |                        |
   |                             |                    |                      |                        |
   |-- 5. Handshake WebSocket ----------------------->|                      |                        |
   |   (/ws?ticket={hash})       |                    |-- 6. EVAL Lua Single-Use (Get & Del) -------->|
   |                             |                    |<- 7. Ticket Valid & Removed ------------------|
   |<- 8. 101 Switching Protocol ---------------------|                      |                        |
   |                             |                    |                      |                        |
   |                             |                    |-- 9. SET session:start & expire ------------->|
   |                             |                    |      (TTL 1800s)     |                        |
   |                             |                    |-- 10. UPDATE consultations (Status: ACTIVE) ->|
   |                             |                    |                      |                        |
   |                             |                    |-- 11. SUBSCRIBE consultation:channel:{id} --->|
   |                             |                    |                      |                        |
   |-- 12. Send Chat / SDP ----->|                    |                      |                        |
   |   (Doctor via Pod 1)        |-- 13. PUBLISH msg to Channel ------------>|                        |
   |                             |                    |<-- 14. Broadcast ----|                        |
   |<- 15. Receive Frame --------|--------------------|   (Forward to Patient via Pod 2)              |
   |                             |                    |                      |                        |
   |                             |                    |                      |   [ WORKER TICKER ]    |
   |                             |                    |                      |   (Scan Expirations)   |
   |                             |                    |                      |<- 16. Tick 1800s Exp --|
   |                             |                    |                      |-- 17. PUBLISH Timeout -|
   |                             |                    |<-- 18. On Message ---|                        |
   |                             |                    |    (SESSION_TIMEOUT) |                        |
   |<- 19. WS Close Frame (1000) ---------------------|                      |                        |
   |   "CONSULTATION_ENDED"      |                    |                      |                        |
   |                             |                    |                      |-- 20. UPDATE DB ------>|
   |                             |                    |                      |   CONSULTATION_ENDED   |
```

### 3. Alur Dispatch Ambulans: Geovalidasi & Alokasi Armada Atomik

```text
CALLER / PATIENT               DISPATCH SERVICE               POSTGRESQL DATABASE             AMBULANCE FLEET
       |                              |                                |                             |
       |-- 1. Emergency Dispatch ---->|                                |                             |
       |   (Lat, Lng Pickup Point)    |                                |                             |
       |                              |-- 2. Verify Bounding Box       |                             |
       |                              |      (In-Service Area Check)   |                             |
       |                              |                                |                             |
       |      [ JIKA DILUAR BOUNDING BOX ]                             |                             |
       |<- 3a. 422 Out of Bounds -----|                                |                             |
       |                              |                                |                             |
       |      [ JIKA DI DALAM AREA ]  |                                |                             |
       |                              |-- 4. BEGIN TRANSACTION         |                             |
       |                              |-- 5. SELECT Nearest Fleet ---->|                             |
       |                              |      WHERE status='AVAILABLE'  |                             |
       |                              |      ORDER BY distance ASC     |                             |
       |                              |      LIMIT 1                   |                             |
       |                              |      FOR UPDATE SKIP LOCKED;   |                             |
       |                              |                                |                             |
       |                              |<- 6a. Zero Rows Returned ------|                             |
       |                              |-- 7a. ROLLBACK ---------------->|                            |
       |<- 8a. 404 No Fleet Available-|                                |                             |
       |                              |                                |                             |
       |                              |<- 6b. Fleet Locked Row Found --|                             |
       |                              |-- 7b. UPDATE Fleet Status ---->|                             |
       |                              |       (Status = 'ASSIGNED')    |                             |
       |                              |-- 8b. INSERT ambulance_request>|                             |
       |                              |       (Status=FLEET_ASSIGNED)  |                             |
       |                              |-- 9b. COMMIT TRANSACTION ----->|                             |
       |                              |                                |                             |
       |                              |-- 10. Dispatch Job Event ----------------------------------->|
       |<- 11. 201 Dispatched --------|                                |                             |
       |    (Fleet ID, Driver Info)   |                                |                             |
       |                              |                                |<- 12. Fleet En Route -------|
       |                              |-- 13. UPDATE ambulance_request>|                             |
       |                              |       (EN_ROUTE_PICKUP)        |                             |
```
