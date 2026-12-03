# WiChat Core Chat — Remediation TODO Checklist

Sumber:
- Audit teknis: [wichat-core-chat-analysis.md](../../wichat-core-chat-analysis.md)
- Rencana fase: [WiChat Core Chat — Rencana Perbaikan (Analisis 3 Des 2026).xlsx](../../WiChat%20Core%20Chat%20—%20Rencana%20Perbaikan%20(Analisis%203%20Des%202026).xlsx)

Total: **28 temuan** (11 P0, 11 P1, 6 P2) dibagi ke **6 fase** + **5 pengecekan/keputusan terbuka**.

---

## Ringkasan Progres

- [ ] **Pengecekan Awal & Keputusan Produksi** (5 item)
- [x] **Fase 0 — Matikan Kebocoran** (`P0-B1`, `P0-B2`, `P0-B8`) — *Hari 1–2*
- [x] **Fase 1 — Pesan Dijamin Sampai** (`P0-B4`, `P0-B5`, `P1-B2`, `P1-B3`) — *Minggu 1*
- [x] **Fase 2 — Realtime & Gateway Tidak Macet** (`P0-B6`, `P0-B3`, `P1-B4`, `P1-B6`, `P1-B8`, `P2-B5`) — *Minggu 1–2*
- [x] **Fase 3 — Performa & Skala** (`P0-B7`, `P2-B3`, `P2-B4`) — *Minggu 2*
- [x] **Fase 4 — Frontend: Muat, Cache & Reconnect** (`P0-F1`, `P0-F2`, `P0-F3`, `P1-F1`, `P1-F2`, `P2-F1`) — *Minggu 2*
- [x] **Fase 5 — Data & Fitur Fondasi** (`P1-B1`, `P1-B5`, `P1-B7`, `P1-F3`, `P2-B1`, `P2-B2`) — *Minggu 2–3*
- [x] **Fase 6 — Perlindungan PII & Enkripsi Pesan (At-Rest)** (`SEC-PII`, `SEC-MSG-REST`) — *Minggu 3–4*
  - *(Catatan: True E2EE ala WhatsApp / Signal-MLS dicatat sebagai opsi terpisah pasca-v1 karena menonaktifkan server-side search ES, preview link/notif, dan plugin server).*

---

## Pengecekan Awal & Keputusan Terbuka (Infra & Produk)

- [ ] **Cek config Kafka produksi (`chat-events`):** pastikan jumlah partisi & retensi topik cukup untuk throughput target (dev default 1 partisi).
- [ ] **Cek reverse proxy & `TRUSTED_PROXIES` (`gateway.wichat.my.id`):** pastikan di Vault `wistudio/wichat/wichat-api-gateway` tidak jatuh ke `127.0.0.1` (kalau salah, limit `P0-B3` jadi 120 pesan/jam untuk *seluruh internet*).
- [ ] **Cek `max_connections` & sizing Postgres host:** pastikan batas koneksi host sebelum `P0-B7` memicu `connection refused` (default PG 100).
- [x] **Keputusan produk — DM lintas-group:** **Diputuskan v1 = scoped di dalam `group_id`** (menjaga isolasi workspace self-hosted 2–500 user dan ACL per group tanpa global directory/federation).
- [x] **Keputusan produk — Thread forum/voice:** **Diputuskan tunda endpoint thread khusus ke pasca-v1**; untuk v1 gunakan `reply_to_id` di `ms-chat` dan LiveKit untuk `voice_only` agar core tetap ringan.

---

## Quick Wins (Bisa Dikerjakan Kapan Saja)

- [x] **[P0-F2 bagian 1]** Perbaiki `has_more: !hasOlder` → `has_more: hasOlder` di `frontend/apps/web/src/features/chat/lib/message-cache-window.ts:279`.
- [x] **[P0-B7 bagian 1]** Set `SetMaxOpenConns(25)`, `SetMaxIdleConns(10)`, `SetConnMaxLifetime(30m)`, `SetConnMaxIdleTime(5m)` di `*sql.DB` `ms-chat` & `ms-user`.
- [x] **[P1-B2 bagian 1]** Tambahkan `m.client_msg_id` ke `baseMessageSelect` di `backend/ms-chat/internal/message/repository/pg_repository.go:51`.

---

## Fase 0 — Matikan Kebocoran (Hari 1–2)

### A1. Bocor Realtime Channel Privat & DM (`[P0-B1]`)
- [x] Sertakan daftar `allowed_user_ids` / status privasi pada event `message.created` (`ms-chat` / `wi-shared/chat-events/events.go`) atau lookup/cache member channel di `api-gateway`.
- [x] Di `backend/api-gateway/internal/kafka/consumers/realtime_fanout.go:117-119`, ganti `r.hub.DeliverGroup` dengan `r.hub.DeliverGroupFiltered` untuk channel `private` & `dm` (dan kosongkan `BodyPreview` pada channel terbatas bila belum terfilter).
- [x] Di `backend/api-gateway/internal/channel/delivery/http/handler_dm.go:41-48`, kirim `dm_created` hanya ke 2 peserta DM via `DeliverGroupFiltered`, bukan `DeliverGroup`.
- [x] Tambah/update unit test bahwa user non-anggota channel privat/DM tidak menerima `channel.activity` atau `dm_created`.

### A2. Attachment Channel Bisa Diakses Tanpa Login (`[P0-B2]`)
- [x] Pisahkan attachment channel ke bucket MinIO **privat** (atau hapus policy public-read untuk prefix `channels/`).
- [x] Buat migrasi tabel `message_attachments (id, channel_id, message_id, uploader_id, object_key, filename, content_type, size_bytes, created_at)`.
- [x] Hapus `"channels/"` dari `publicKeyPrefixes` di `backend/api-gateway/internal/files/delivery/http/handler.go:50-59`.
- [x] Set header `Cache-Control: private, no-store` untuk object `channels/*` dan wajibkan bearer token + cek akses baca (`AssertGroupChannelAccess` atau signed short-lived URL).
- [x] Tambah test akses `/files/.../channels/...` menolak request tanpa token / non-member (401/403).

### A3. Langganan WS Tidak Dicabut Saat Ban / Kick / Cabut Izin (`[P0-B8]`)
- [x] Emit event invalidasi akses (`user.access_revoked` / `channel.acl_updated`) via Kafka / Redis Pub/Sub saat member di-ban, di-kick, atau permission/role berubah di `ms-user`.
- [x] Tambah `Hub.RevokeUserChannel(userID, channelID)` dan `Hub.DisconnectUser(userID)` di `backend/api-gateway/internal/realtime/hub/hub.go`.
- [x] Konsumsi event invalidasi di `api-gateway` untuk memutus/unsubscribe koneksi WS aktif secara langsung.
- [x] Verifikasi `make check` di `wi-shared`, `ms-user`, `ms-chat`, dan `api-gateway`.

---

## Fase 1 — Pesan Dijamin Sampai (Minggu 1)

### B1. Klaim Outbox di Luar Transaksi + Head-of-Line Blocking (`[P0-B4]`)
- [x] Tambah migrasi kolom `next_attempt_at timestamptz NOT NULL DEFAULT now()`, `locked_until timestamptz`, dan `dead_lettered_at timestamptz` pada `event_outbox`.
- [x] Ubah `ClaimPending` (`backend/ms-chat/internal/outbox/repository/pg_repository.go:52-64`) menjadi satu `UPDATE ... WHERE id IN (SELECT ... FOR UPDATE SKIP LOCKED) RETURNING ...` yang atomik.
- [x] Tambah exponential backoff pada `next_attempt_at` saat publish gagal dan pindahkan ke dead-letter setelah N percobaan (mis. 20) agar tidak memblokir baris baru.
- [x] Tambah pembersihan periodik baris `published_at < now() - interval '7 days'`.
- [x] Tambah test konkurensi / klaim ulang saat rolling deploy.

### B2. Consumer Kafka Skip Commit & Lewati Backlog (`[P0-B5]`)
- [x] Hapus pola `"skipping commit"` + `continue` di `backend/ms-chat/internal/search/delivery/kafka/indexer.go:52-56` dan `backend/api-gateway/internal/kafka/consumers/realtime_fanout.go:54-62`.
- [x] Retry in-place dengan capped exponential backoff (atau kirim ke dead-letter topic sebelum commit offset).
- [x] Jadikan `StartOffset` dapat dikonfigurasi di `backend/wi-shared/infra/kafka/consumer.go:57` (`FirstOffset` untuk `ms-chat-search-indexer`, `LastOffset` untuk `api-gateway` fanout).
- [x] Buat job/CLI backfill Postgres → Elasticsearch yang idempoten (memakai `messages.id` / `public_id` sebagai doc ID).

### B3. Urutan & Idempotensi Pesan (`[P1-B2]`, `[P1-B3]`)
- [x] `[P1-B2]` Tambahkan `m.client_msg_id` ke `baseMessageSelect` (`backend/ms-chat/internal/message/repository/pg_repository.go:51`).
- [x] `[P1-B2]` Hapus `SELECT` pra-insert `FindByClientMsgIDInChannel` di `CreateChannelMessage` (`service.go:188`), andalkan unique index `messages_channel_author_client_msg_key` lalu fetch hanya saat `ErrConflict`.
- [x] `[P1-B3]` Pindahkan `UPDATE channels SET message_seq = message_seq + 1` (`pg_repository.go:640-720`) ke akhir transaksi (atau ke tabel `channel_counters` terpisah) setelah lookup `group_id` agar lock baris `channels` sesingkat mungkin.
- [x] Verifikasi `make check` di `ms-chat`, `wi-shared`, dan `api-gateway`.

---

## Fase 2 — Realtime & Gateway Tidak Macet (Minggu 1–2)

### C1. Fanout WS Blocking per Koneksi (`[P0-B6]`)
- [x] Bungkus setiap `*websocket.Conn` di `backend/api-gateway/internal/realtime/hub/hub.go` dengan struct `clientConn` berisi buffered channel (mis. `send chan []byte`, ukuran 256) + goroutine write-pump khusus.
- [x] Terapkan `context.WithTimeout(..., 15*time.Second)` pada setiap `WriteText` di write-pump (hapus `context.Background()` di goroutine fanout).
- [x] Ubah `deliverToBucket` / `DeliverGroupFiltered` menjadi non-blocking `select { case c.send <- payload: default: evictSlowConn(c) }`.
- [x] Tambah unit test slow-consumer eviction di `hub/test`.

### D1. Rate Limit 120 Pesan/Jam Per-IP (`[P0-B3]`)
- [x] Ganti key rate limit tulis chat (`backend/api-gateway/internal/chat/delivery/http/routes.go:12, 24`, `ratelimit.go:93`) menjadi per **`user_id`** (mis. 40 pesan/menit/user, burst 10) dengan backend Redis (`INCR`/`EXPIRE` atau Lua token bucket).
- [x] Tambahkan rate limit pada route `PATCH`, `DELETE`, `POST .../reactions`, dan `PUT/DELETE .../pins` (`routes.go:26-31`).
- [x] Pertahankan limiter per-IP hanya sebagai guard anti-DDoS dengan batas jauh lebih tinggi (mis. 5.000 req/menit/IP).

### C2. Gateway Multi-Replika & Zero-Downtime Deploy (`[P1-B4]`)
- [x] Pindahkan broadcast WS yang dipicu HTTP (`handler_presence.go:81`, `handler_dm.go:46`, `server_handler.go:71-76`) ke Kafka atau Redis Pub/Sub agar semua replika `api-gateway` menerima fanout.
- [x] Konfigurasi `deploy/compose/api-gateway.yml` agar siap di belakang reverse proxy dengan `rolling-swap` (tidak terkunci stop-then-start di `127.0.0.1:3000`).

### C3. Envelope WS, Error Auth Subscribe & Cleanup (`[P1-B6]`, `[P1-B8]`, `[P2-B5]`, + kontrak backend `[P0-F1]`)
- [x] `[P0-F1 backend]` Tambahkan `group_id` dan `channel_id` ke semua frame chat WS di `backend/wi-shared/realtime/chat_event.go:50-53` dan `envelope_from_chat_events.go`.
- [x] `[P1-B6]` Tambahkan `MentionedUserIDs []string \`json:"mentioned_user_ids,omitempty"\`` ke `realtime.MessagePayload` (`wi-shared/realtime/chat_event.go:33-47`) dan populate di `messagePayloadFromEvent`.
- [x] `[P1-B8]` Kirim frame `subscribe.denied` (`code: "unauthenticated"`) saat `AssertGroupChannelAccess` gagal dengan `codes.Unauthenticated` di `ws/handler.go:260-274`.
- [x] `[P2-B5]` Pastikan validasi `WEB_ORIGIN` konsisten dan cegah slice retensi memori berlebih di `ratelimit.go:54`.
- [x] Verifikasi `make check` di `wi-shared` dan `api-gateway`.

---

## Fase 3 — Performa & Skala (Minggu 2)

### D2. Pool Postgres Tanpa Batas & Query Amplification (`[P0-B7]`)
- [x] Konfigurasi `SetMaxOpenConns`, `SetMaxIdleConns`, `SetConnMaxLifetime`, `SetConnMaxIdleTime` di inisialisasi `*sql.DB` `ms-chat` (`server_run.go:51`) dan `ms-user`.
- [x] Gabungkan `display_name` & `avatar_url` ke `AssertGroupChannelAccessResponse` (`channel.proto` + `ms-user`) untuk menghapus RPC ganda `userAuth.Me` di `CreateChannelMessage` (`ms-chat/internal/message/service/service.go:251`).
- [x] Tambahkan cache Redis/in-memory ber-TTL pendek untuk validasi session dan permission channel/role (dengan invalidasi saat session dicabut, role/override diubah, atau member berubah).

### D3. Beban Wire & Tuning Kafka/ES (`[P2-B3]`, `[P2-B4]`)
- [x] `[P2-B3]` Ganti nama consumer group `api-gateway-realtime-<hostname>` (`api-gateway/internal/config/config.go:212-222`) ke ID stabil per instance/replika agar tidak menumpuk group mati di Kafka.
- [x] `[P2-B3]` Ubah `SearchIndexer` (`indexer.go`) agar melakukan batch ES `_bulk` alih-alih request per dokumen.
- [x] `[P2-B4]` Ringkas payload `MessageReactions` di `ListByChannel` (`ms-chat/internal/message/repository/pg_repository.go:88`) menjadi `count` + `reacted_by_me` (lazy-load daftar user saat hover/klik).

---

## Fase 4 — Frontend: Muat, Cache & Reconnect (Minggu 2)

### E1. Isolasi Channel Frame WS (`[P0-F1]`)
- [x] Update `RealtimeChatEventSchema` (`frontend/packages/contracts/src/chat/message.ts:97-123`) untuk menerima `group_id` dan `channel_id`.
- [x] Filter event di `dispatchChatFrame` (`frontend/apps/web/src/integrations/realtime/gateway-socket.ts:148-167`) agar hanya memanggil handler bila `parsed.channel_id === ch.channelId && parsed.group_id === ch.groupId`.

### E2. Jump-to-Message Pagination & Window Celah Seq (`[P0-F2]`)
- [x] Perbaiki `installContextMessageWindow` (`frontend/apps/web/src/features/chat/lib/message-cache-window.ts:279`): `has_more: !hasOlder` → `has_more: hasOlder`.
- [x] Di `applyMessageToInfinite` / `useChannelRealtime.onMessageCreated` (`use-channel-realtime.ts:77-80`), jika `data?.meta?.newestTrimmed === true`, jangan append pesan WS baru ke window historis—cukup naikkan counter unread / *Jump to latest*, lalu reload window terbaru saat user klik *Jump to latest*.

### E3. Reconnect & Resync Channel Non-Aktif (`[P0-F3]`)
- [x] Di `gateway-socket.ts:230-233`, saat reconnect (`hasConnectedOnce`), invalidate semua cache `[Q_CHANNEL_MESSAGES]` non-aktif (`refetchType: "none"`) agar pindah channel memicu fetch terbaru. *(Diimplementasikan di `useChannelRealtime.onReconnect` yang dipanggil oleh `gateway-socket.ts` saat reconnect).*
- [x] Set `refetchOnReconnect: false` di `channelMessagesQueryOpts` (`frontend/apps/web/src/services/message/message.query.ts:41`) supaya `replayGapAfterSeq` menangani catch-up channel aktif tanpa refetch multi-page paralel.

### E4. Recovery Pesan Gagal & Auth Refresh WS (`[P1-F1]`, `[P1-F2]`)
- [x] `[P1-F1]` Hapus `await queryClient.cancelQueries({ queryKey })` dari `onMutate` kirim pesan (`message.mutation.ts:54`) dan andalkan deduplikasi `client_msg_id` + sorting `channel_seq`.
- [x] `[P1-F1]` Pada `onError` (`message.mutation.ts:83-89`), pertahankan pesan dengan `status: "failed"` beserta tombol **Retry** (pakai `client_msg_id` yang sama) dan **Discard**.
- [x] `[P1-F2]` Gunakan `ensureAccessToken()` di `ws.open` (`gateway-socket.ts:216`) alih-alih `forceRefreshAccessToken()` (khususkan `forceRefreshAccessToken()` untuk `presence.auth_required`).
- [x] `[P1-F2]` Tangani `subscribe.denied` (`gateway-socket.ts:260-262`) dengan menampilkan error akses / re-query `groupChannelsQueryOpts`.

### E5. Performa Render Frontend (`[P2-F1]`)
- [x] Throttle `handleScroll` di `frontend/apps/web/src/features/chat/lib/use-chat-scroller.ts:276-326`.
- [x] Evaluasi penghapusan remount penuh `key={channelId}` di `channel-route-page.tsx:17` bila aman, serta bersihkan komponen demo mati `ChannelView` (`channel-view.tsx`). *(Dipertahankan: `key={channelId}` mengisolasi state scroller/draft antar channel dan `ChannelView` masih dipakai oleh `/dev/chat-ui/page.tsx`).*
- [x] Verifikasi `cd frontend/apps/web && pnpm format && pnpm lint && pnpm typecheck` + unit test `src/features/chat/lib/test/` *(E2E Playwright reconnect/jump belum dijalankan tanpa stack aktif)*.

---

## Fase 5 — Data & Fitur Fondasi (Minggu 2–3)

### F1. Soft Delete, `updated_at` & Delta Sync (`[P1-B1]`)
- [x] Migrasi tambah `updated_at timestamptz NOT NULL DEFAULT now()`, `deleted_at timestamptz`, `deleted_by uuid` pada `messages` + index `(channel_id, updated_at)`.
- [x] Perbaiki FK `messages.author_id` (`00021_messages.sql:8`) dan `channels.created_by` (`00012_channels.sql:8`) agar mendukung penghapusan/anonimisasi user (`ON DELETE SET NULL` / sentinel user).
- [x] Ubah `DeleteByPublicIDWithOutbox` (`backend/ms-chat/internal/message/repository/pg_repository.go:377-406`) menjadi soft delete.
- [x] Dukung query `?updated_after=` di `ListChannelMessages` untuk sinkronisasi edit/hapus saat reconnect.

### F2. Filter ACL Search & Mentions di Dalam Query + PG FTS Fallback (`[P1-B5]`)
- [x] Kirim `allowedChannelIDs` sebagai filter `terms` `channel_id` langsung ke Elasticsearch di `SearchMessages` & `SearchFiles` (hapus post-filter `limit*3` di `search/service/service.go:65-95`).
- [x] Ubah mapping `author_display_name` di ES menjadi `text` (dan sinkronkan saat user ganti nama) serta hapus/tandai attachment di ES saat pesan dihapus.
- [x] Tambahkan fallback pencarian Postgres GIN `to_tsvector` di `ms-chat` saat Elasticsearch down.
- [x] Terapkan filter `allowedChannelIDs` langsung di query SQL `ListForMentionedUser` dan `CountUnread` (`mention/service/service.go:120-147, 188`).

### F3. Read State, Unread Count & Typing Indicators (`[P1-B7]`, `[P1-F3]`)
- [x] `[P1-B7]` Buat migrasi tabel `channel_read_states (user_id, channel_id, last_read_seq, updated_at)` + endpoint mark-as-read dan hitung unread di `ListGroupChannels` dari `channels.message_seq - last_read_seq`.
- [x] `[P1-B7]` Tambah relay ephemeral `typing.start` di WS gateway via Redis Pub/Sub / hub (dengan throttle per user/channel).
- [x] `[P1-F3]` Hubungkan data unread ke badge/dot `ProductionChannelSidebar` & `SidebarChannelRow`, divider *"New messages"* di timeline, serta UI indikator typing di atas `ChatComposer`.

### F4. Skema DB & Streaming Attachment (`[P2-B1]`, `[P2-B2]`)
- [x] `[P2-B1]` Hapus index redundan `messages_channel_created_at` (`00021_messages.sql:14`), tambah guard keunikan pasangan DM di `dm_participants` (`00055_dm_participants.sql`).
- [x] `[P2-B2]` Hubungkan `UploadChannelAttachment` (`ms-chat/internal/message/service/service.go:806-883`) dengan tabel `message_attachments`, ganti buffer 25 MiB di RAM `api-gateway` (`handler_message.go:256`) dengan presigned URL / streaming, dan tambah GC untuk upload yatim di MinIO.

---

## Fase 6 — Perlindungan PII & Enkripsi Pesan (Minggu 3–4)

### G1. Perlindungan Data Pribadi / PII (`[SEC-PII]`)
- [x] Tambah helper envelope/AEAD encryption (`AES-256-GCM`) + blind-index HMAC-SHA256 di `backend/wi-shared` dengan master key dari Vault/env (mendukung rotasi key via `key_version`).
- [x] Enkripsi kolom PII sensitif di `ms-user` (`users.email` + `email_hmac` untuk lookup login, `birth_date`, `oauth_accounts` identifiers, `mfa_totp` secret) beserta migrasi backfill aman.
- [x] Audit & redaksi PII di logger (`logger.go`), error payloads, dan DTO publik agar `email`, `ip_address`, dan token tidak pernah bocor ke log plaintext atau response non-pemilik.
- [x] Tambah test unit & migrasi round-trip encrypt/decrypt + lookup HMAC.

### G2. Enkripsi Pesan At-Rest (`[SEC-MSG-REST]`)
- [x] Tambah kolom `body_ciphertext` / `encryption_key_version` (atau enkripsi transparan `messages.body` + `channel_last_message` di layer repository `ms-chat`) memakai DEK per-channel/workspace yang dibungkus KEK dari Vault.
- [x] Enkripsi attachment payload di MinIO (SSE-S3 / SSE-C atau envelope encryption di `ms-chat` sebelum `PutChannelAttachment`, didekripsi saat `ServeFile` setelah verifikasi akses).
- [x] Pastikan search indexing (`ms-chat-search-indexer`) dan TLS in-transit tetap berjalan aman tanpa menyimpan plaintext di backup/dump Postgres.

### G3. Opsi Lanjutan Pasca-v1 — True E2EE ala WhatsApp (`[SEC-E2EE-V2]`, Opsional / Override Non-Goal v1)
- [ ] Registrasi identitas & pre-key bundle per-device (`X3DH` / `Sender Keys` untuk grup atau `MLS`) di `ms-user`.
- [ ] Client-side key backup/recovery PIN + verifikasi fingerprint antar-user.
- [ ] Pindahkan pencarian pesan dari Elasticsearch server-side ke indeks terenkripsi lokal di client (Web/Electron/RN).
