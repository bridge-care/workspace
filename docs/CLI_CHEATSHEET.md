# Perintah pengembangan Bridge Care

Jalankan perintah dari root workspace kecuali disebut lain. `backend/` dan `frontend/` adalah repositori terpisah. Gunakan backend minimal commit `2af30b3`.

## Persiapan lokal

```bash
bash scripts/generate-secrets
```

```powershell
pwsh -File scripts/generate-secrets.ps1
```

Isi `POSTGRES_ADMIN_PASSWORD` dan `MIDTRANS_SERVER_KEY` di `.env`. Gunakan kunci Midtrans sandbox untuk pengembangan dengan gateway. Compose tetap meminta `MIDTRANS_SERVER_KEY` saat memakai `APP_ENV=test`; nilai contoh cukup untuk simulasi. `scripts/setup.sh` dan `scripts/setup.ps1` tetap bisa dipakai untuk membuat rahasia yang sama. Skrip tidak menarik image atau memulai kontainer.

`APP_ENV` berlaku untuk semua layanan backend di Compose: `development` (bawaan), `test` (pembayaran simulasi), atau `production`.

## Docker Compose

`MIDTRANS_CLIENT_KEY` adalah kunci publik untuk jendela pembayaran Snap; jika kosong, jendela itu tidak dimuat.

```bash
docker compose config --quiet
docker compose pull postgres redis nats jaeger mailpit caddy
docker compose up -d --build --wait
docker compose ps
docker compose logs -f identity payment caddy
docker compose down
```

`down` tanpa `-v` mempertahankan data. Compose memakai `postgres_services_data`; jangan menghapus volume `postgres_data` lama jika datanya masih diperlukan.

Jika subnet proxy bentrok dengan jaringan Docker lain, LAN, atau VPN, ganti `PROXY_SUBNET` di `.env`. Pilih `PROXY_DYNAMIC_IP_RANGE` di dalam subnet baru dan setel `CADDY_PROXY_IP` ke alamat dalam subnet yang berada di luar rentang dinamis. Layanan mempercayai header IP klien hanya dari alamat Caddy itu.

Untuk menjalankan frontend di host, siapkan Bun `1.4.0` atau lebih baru. Salin `frontend/.env.example` ke `frontend/.env` bila belum ada dan arahkan `VITE_PROXY_TARGET` ke `http://127.0.0.1:28488` saat Caddy berjalan. Port Vite host bawaan `28481`.

```bash
cd frontend
bun install --frozen-lockfile
bun run dev
```

| Alamat host | Layanan | Variabel |
| :--- | :--- | :--- |
| `127.0.0.1:28482` | PostgreSQL | `POSTGRES_HOST_PORT` |
| `127.0.0.1:28483` | Redis | `REDIS_HOST_PORT` |
| `127.0.0.1:28485` | Mailpit SMTP | `MAILPIT_SMTP_PORT` |
| `127.0.0.1:28486` | Mailpit UI | `MAILPIT_WEB_PORT` |
| `127.0.0.1:28487` | Jaeger UI | `JAEGER_UI_PORT` |
| `127.0.0.1:28488` | Caddy HTTP, API, dan WebSocket | `CADDY_HTTP_PORT` |

NATS mendengarkan pada `nats:4222` di Compose. Port host `28484` hanya dicadangkan untuk konfigurasi lokal yang memang memerlukan relay dari host. `split-db` tidak memerlukan port tersebut karena snapshot masuk ke outbox, lalu relay dalam Compose mengirimkannya.

### Data awal di Docker Compose

Setelah layanan siap, jalankan perintah berikut dari Bash. Seed hanya tersedia pada `APP_ENV=development` atau `test`. Identity membuat akun `admin@bridgecare.id` dan akun contoh lain dengan `USER_DEFAULT_PASSWORD` (8-72 byte). Masukkan kata sandi saat diminta agar tidak tercatat di riwayat shell. Menjalankan seed ulang tidak mengganti kata sandi akun yang sudah ada.

```bash
(
  set -e
  read -r -s -p 'Kata sandi akun seed: ' USER_DEFAULT_PASSWORD
  printf '\n'
  export USER_DEFAULT_PASSWORD
  docker compose exec -T -e USER_DEFAULT_PASSWORD identity /bin/service seed
  for service in booking consultation ambulance; do
    docker compose exec -T "$service" /bin/service seed
  done
)
```

Booking mengisi katalog, consultation mengisi jadwal dokter, dan ambulance mengisi area cakupan serta armada. Payment, notification, dan reporting tidak memiliki perintah `seed`.

## Kubernetes lokal dengan kind

Siapkan Docker dengan kontainer Linux, Go 1.20 atau lebih baru, kubectl, dan [kind v0.33.0](https://kind.sigs.k8s.io/docs/user/quick-start/#installation). Skrip menemukan biner kind di `PATH` atau `$(go env GOPATH)/bin`. Dari root workspace:

```bash
go install sigs.k8s.io/kind@v0.33.0
bash scripts/kind-up
kubectl --kubeconfig "$HOME/.kube/bridgecare" -n bridgecare get deployments,statefulsets,pods,pvc,networkpolicies
kubectl --kubeconfig "$HOME/.kube/bridgecare" -n bridgecare logs deployment/payment --all-pods=true
read -r -p 'URL Bridge Care yang dicetak kind-up: ' kind_url
curl "${kind_url%/}/api/v1/health"
```

Perintah PowerShell `pwsh -File scripts/kind-up.ps1` belum diuji. Skrip dapat dijalankan ulang untuk membangun image baru tanpa mengubah konteks kubectl aktif. Jangan jalankan Compose dan kind bersamaan jika RAM terbatas. Jika Compose memakai port `28488`, kind memakai port loopback lain. Gunakan alamat yang dicetak skrip untuk `curl` dan browser.

- Skrip membaca `.env` atau berkas yang ditentukan `ENV_FILE`, dengan format satu `KEY=VALUE` per baris tanpa ekspansi shell. Isi rahasia yang sama seperti Compose. `APP_ENV=test` memakai simulasi pembayaran backend. Frontend produksi tidak menyediakan HMR atau simulator webhook Vite. `MIDTRANS_CLIENT_KEY` dan `MIDTRANS_SNAP_URL` menjadi bagian dari bundel publik frontend saat build.
- PostgreSQL memakai data baru yang terpisah dari Compose. Kata sandi database tidak dirotasi saat skrip dijalankan ulang. Jika Firebase dipakai, `FIREBASE_CREDENTIALS_FILE` pada kind menunjuk berkas JSON di **host**, bukan path kontainer.
- Di kind, Caddy melihat IP gateway Docker untuk semua permintaan dari host. Gunakan Compose untuk menguji pembatasan laju berdasarkan IP klien asli. Backend menerima header penerusan dari CIDR pod kind. NetworkPolicy membatasi lalu lintas masuk, termasuk akses JWKS dari layanan yang membutuhkan. Karena JWKS berbagi listener HTTP Identity, pembatasan jaringan tidak membedakan JWKS dari rute HTTP Identity lainnya. Kind memerlukan dukungan `nftables` dan `nfnetlink_queue` di kernel Docker.
- Gunakan port-forward bila perlu memeriksa layanan internal. Jalankan pada terminal terpisah dan hentikan dengan `Ctrl+C`. Pilih port lain dalam blok Bridge Care jika Compose memakainya.

```bash
kubectl --kubeconfig "$HOME/.kube/bridgecare" -n bridgecare port-forward svc/postgres 28482:5432
kubectl --kubeconfig "$HOME/.kube/bridgecare" -n bridgecare port-forward svc/redis 28483:6379
kubectl --kubeconfig "$HOME/.kube/bridgecare" -n bridgecare port-forward svc/mailpit 28485:1025 28486:8025
kubectl --kubeconfig "$HOME/.kube/bridgecare" -n bridgecare port-forward svc/jaeger 28487:16686
```

**Menghapus klaster akan menghapus seluruh data di dalamnya, termasuk database, Redis, data JetStream, dan lampiran di PVC kind.** Data Compose tidak ikut terhapus. Hentikan port-forward terlebih dahulu. Untuk menghapus hanya klaster `bridgecare`:

```bash
bash scripts/kind-down
```

Di PowerShell, jalankan `go run scripts/kind.go down` dari root workspace.

### Data awal di kind

Setelah pod siap, jalankan dari Bash. Sama seperti di Compose, `seed` hanya tersedia pada `APP_ENV=development` atau `test`. Gunakan kata sandi yang dimasukkan saat diminta untuk akun `admin@bridgecare.id`. Perintah mengirim kata sandi lewat stdin ke pod identity.

```bash
(
  set -e -o pipefail
  read -r -s -p 'Kata sandi akun seed: ' USER_DEFAULT_PASSWORD
  printf '\n'
  kube=(kubectl --kubeconfig "$HOME/.kube/bridgecare" -n bridgecare)
  printf '%s\n' "$USER_DEFAULT_PASSWORD" | "${kube[@]}" exec -i deployment/identity -- sh -c '
    IFS= read -r USER_DEFAULT_PASSWORD || exit 1
    export USER_DEFAULT_PASSWORD
    exec /bin/service seed
  '
  for service in booking consultation ambulance; do
    "${kube[@]}" exec "deployment/$service" -- /bin/service seed
  done
)
```

## Pemindahan data monolith

### Menyiapkan salinan sumber dari volume lama

Prosedur ini untuk volume dari pemasangan lama. Jika pemasangan tersebut masih menyala, tutup trafik tulis dan hentikan semua penulis, termasuk API, worker, dan pekerjaan berkala dari luar Compose. Biarkan relay lama mengirim sisa outbox, lalu hentikan relay dan PostgreSQL lama sebelum menyalin volume. Jangan nyalakan kembali penulis selama pemindahan. Tinjau `dead_events` karena isinya tidak disalin.

Compose lama memakai volume `postgres_data` dan image `postgis/postgis:16-3.5-alpine`. Isi `LEGACY_VOLUME` dengan nama volume sebenarnya, misalnya `bridge-care_postgres_data` jika nama proyek Compose lama `bridge-care`. Isi `LEGACY_POSTGRES_USER` dan `LEGACY_POSTGRES_DB` sesuai klaster lama, serta `BACKUP_DIR` dengan path absolut direktori cadangan di luar Git yang hanya dapat diakses pengguna yang berwenang. Gunakan nama kontainer dan volume salinan yang belum dipakai. Hentikan prosedur jika ada perintah yang gagal.

```bash
docker volume inspect "$LEGACY_VOLUME"
docker volume create bridgecare_monolith_dump_data
docker run --rm --network none --entrypoint sh \
  --mount "type=volume,source=$LEGACY_VOLUME,target=/source,readonly,volume-nocopy" \
  --mount type=volume,source=bridgecare_monolith_dump_data,target=/copy \
  postgis/postgis:16-3.5-alpine -c 'cp -a /source/. /copy/'
docker run -d --name bridgecare_monolith_dump --network none \
  --mount type=volume,source=bridgecare_monolith_dump_data,target=/var/lib/postgresql/data \
  postgis/postgis:16-3.5-alpine
```

Setelah PostgreSQL pada kontainer `bridgecare_monolith_dump` siap, buat cadangan. Kontainer ini membuka salinan fisik, bukan volume lama. Volume lama tetap utuh dan tidak dihapus.

```bash
umask 077
docker exec bridgecare_monolith_dump pg_dump -Fc -U "$LEGACY_POSTGRES_USER" \
  -d "$LEGACY_POSTGRES_DB" > "$BACKUP_DIR/monolith.dump"
docker stop bridgecare_monolith_dump
```

Ekspor `POSTGRES_PASSWORD` khusus untuk klaster pemulihan tanpa menuliskannya ke riwayat shell. Pulihkan cadangan ke klaster terpisah pada `127.0.0.1:28497`, bukan `28482` yang dipakai Compose tujuan. Gunakan port loopback lain bila `28497` sudah terpakai. Jalankan `createdb` dan `pg_restore` setelah PostgreSQL siap.

```bash
docker run -d --name bridgecare_monolith_copy -e POSTGRES_PASSWORD \
  -p 127.0.0.1:28497:5432 \
  --mount type=volume,source=bridgecare_monolith_copy_data,target=/var/lib/postgresql/data \
  postgis/postgis:16-3.5-alpine
docker exec bridgecare_monolith_copy createdb -U postgres -T template0 bridgecare_db
docker exec -i bridgecare_monolith_copy pg_restore --exit-on-error --no-owner \
  --no-privileges -U postgres -d bridgecare_db < "$BACKUP_DIR/monolith.dump"
```

Setel `MONOLITH_COPY_ADMIN_URL` untuk database `bridgecare_db` pada klaster pemulihan. Dari root workspace, ambil SQL migrasi lama dari commit backend `69e7ff5` tanpa mengganti checkout. Perintah menerapkan migrasi yang belum tercatat di `schema_migrations`, termasuk migrasi yang mengisi `identity_attachment_grants`. Siapkan klien `psql` dan `tar`. Periksa URL sebelum menjalankan perintah ini; jangan arahkan ke klaster lama atau tujuan.

```bash
(
  set -eu -o pipefail
  export LC_ALL=C
  : "${MONOLITH_COPY_ADMIN_URL:?isi URL admin salinan monolith}"
  migration_dir=$(mktemp -d "${TMPDIR:-/tmp}/bridgecare-migrations.XXXXXX")
  trap 'rm -f -- "$migration_dir"/migrations/*.sql; rmdir "$migration_dir"/migrations "$migration_dir"' EXIT
  (cd backend && git archive --format=tar 69e7ff5 migrations) | tar -xf - -C "$migration_dir"
  for migration in "$migration_dir"/migrations/*.up.sql; do
    version=${migration##*/}
    version=${version%.up.sql}
    applied=$(psql -XAt "$MONOLITH_COPY_ADMIN_URL" -c \
      "SELECT 1 FROM public.schema_migrations WHERE version = '$version';")
    if [ "$applied" != 1 ]; then
      psql -X -v ON_ERROR_STOP=1 "$MONOLITH_COPY_ADMIN_URL" --single-transaction \
        -f "$migration" \
        -c "INSERT INTO public.schema_migrations (version) VALUES ('$version');"
    fi
  done
)
```

Buka `psql` dengan `psql -X "$MONOLITH_COPY_ADMIN_URL"`, buat peran baca-saja pada salinan, dan isi kata sandinya saat diminta oleh `\password`. Jangan gunakan peran admin untuk `split-db`.

```sql
CREATE ROLE split_reader LOGIN;
GRANT CONNECT ON DATABASE bridgecare_db TO split_reader;
GRANT USAGE ON SCHEMA public TO split_reader;
GRANT SELECT ON ALL TABLES IN SCHEMA public TO split_reader;
GRANT SELECT ON SEQUENCE public.outbox_seq_seq TO split_reader;
\password split_reader
```

Cadangkan lampiran. Pertahankan volume `uploads_data` atau salin jika proyek Compose berubah. Pertahankan nama berkas dan pastikan pengguna `app` pada layanan identity dapat membacanya.

### Mengisi database layanan

1. Siapkan NATS tujuan yang terpisah dan kosong.
2. Mulai layanan berikut pada tujuan kosong agar binary masing-masing menerapkan migrasi. Jangan mulai Caddy atau izinkan trafik tulis. Hentikan ketujuh layanan setelah sehat; biarkan dependensi berjalan.

   ```bash
   docker compose up -d --build --wait postgres redis nats jaeger mailpit identity booking consultation ambulance payment notification reporting
   docker compose stop identity booking consultation ambulance payment notification reporting
   ```

   PostgreSQL menginisialisasi database dan peran saat volume baru dibuat. Bila perlu mengulang inisialisasi di klaster Compose yang sama, gunakan `bash scripts/init-databases` atau `pwsh -File scripts/init-databases.ps1`. Perintah ini tidak merotasi password.

3. Siapkan Go sesuai `backend/go.mod` dan klien `psql`. Ekspor `SPLIT_SOURCE_DATABASE_URL` untuk salinan monolith dan ketujuh URL tujuan: `SPLIT_IDENTITY_DATABASE_URL`, `SPLIT_BOOKING_DATABASE_URL`, `SPLIT_CONSULTATION_DATABASE_URL`, `SPLIT_AMBULANCE_DATABASE_URL`, `SPLIT_PAYMENT_DATABASE_URL`, `SPLIT_NOTIFICATION_DATABASE_URL`, dan `SPLIT_REPORTING_DATABASE_URL`. Pakai peran baca-saja untuk sumber dan pemilik database masing-masing untuk tujuan. Nama database tujuan sama dengan nama layanannya. Contoh bentuk URL:

   ```text
   SPLIT_SOURCE_DATABASE_URL=postgres://split_reader:GANTI_PASSWORD_SUMBER@127.0.0.1:28497/bridgecare_db?sslmode=disable
   SPLIT_IDENTITY_DATABASE_URL=postgres://identity:GANTI_PASSWORD_IDENTITY@127.0.0.1:28482/identity?sslmode=disable
   ```

   Jangan menaruh URL berisi kata sandi asli di Git atau riwayat shell. Pastikan tidak ada proses yang menulis ke salinan sumber selama impor.
4. Jalankan `bash scripts/split-db` atau `pwsh -File scripts/split-db.ps1`. Skrip menolak tujuan berisi data, mempertahankan ID dan waktu, mencocokkan jumlah baris dan total ledger finansial, lalu melanjutkan sequence outbox. Setelah impor, skrip memeriksa ulang jumlah baris, total ledger, dan batas sequence outbox pada sumber. Perubahan isi baris yang tidak mengubah ketiganya tidak terdeteksi.

   Salinan lintas layanan dibangun ulang lewat snapshot; `inbox`, `outbox`, `dead_events`, dan `schema_migrations` sumber tidak disalin. Data ekspor berada di direktori sementara milik pengguna dan dihapus saat program selesai; gunakan direktori sementara pada penyimpanan yang dibatasi aksesnya. Bila program dimatikan paksa, periksa direktori `bridgecare-split-*` yang tertinggal.
5. Jika terjadi kegagalan, transaksi database yang sedang diimpor dibatalkan. Database yang sudah dilaporkan selesai tetap berisi data. Jangan menjalankan ulang terhadap tujuan yang sama sebelum memeriksa hasil dan menyiapkan tujuan kosong dari cadangan. Jika kegagalan terjadi saat `ledger-opening-balance` atau `republish`, lanjutkan dari perintah backend yang gagal sesuai pesannya; jangan menyalin data kedua kali.
6. Jalankan kembali ketujuh layanan tanpa membuka trafik. Tunggu relay mengirim snapshot identity, pesanan, armada, dan ledger. Periksa proyeksi tujuan, outbox yang belum terkirim, dan antrean notifikasi sebelum membuka trafik.

Gunakan versi `payment` yang menandai settlement yang diumumkan ulang dengan `reannounced=true` dan versi `notification` yang mengabaikan event bertanda itu. Saat uji pemindahan, gunakan Mailpit tanpa kredensial push dan pastikan tidak ada email historis atau delivery baru akibat pemindahan. Mulai frontend dan Caddy setelah pemeriksaan rute dan data selesai.

## Perintah repositori aplikasi

Backend dari `backend/`. Siapkan Docker untuk tes integrasi yang memakai Testcontainers.

```bash
go vet ./...
GOMAXPROCS=4 go test -p 2 -parallel 2 -race ./...
```

Untuk seed dan republish dari host, lihat [perintah per layanan di backend](https://github.com/bridge-care/backend#mengisi-data-awal-dan-menerbitkan-ulang-snapshot).

Frontend dari `frontend/`:

```bash
bun run lint
bun run format:check
bun run test
bun run test:coverage
bun run build
```

## Docker di WSL2

```bash
wsl -u root -e systemctl status docker
```

Jika daemon perlu dimulai ulang, pastikan kontainer lain tidak sedang melayani pekerjaan aktif. `wsl --shutdown` menghentikan semua distribusi WSL.
