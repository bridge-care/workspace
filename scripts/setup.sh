set -e

echo "Inisialisasi lingkungan Bridge Care Workspace..."

if [ ! -f ".env" ]; then
    (umask 077 && tr -d '\r' < .env.example > .env)
    echo "Berkas .env dibuat dari .env.example."
else
    echo "Berkas .env sudah tersedia."
fi

if grep -qE '^POSTGRES_PASSWORD=[[:space:]]*$' .env; then
    postgres_password="$(od -An -N24 -tx1 /dev/urandom | tr -d ' \n')"
    env_content="$(tr -d '\r' < .env)"
    printf '%s\n' "${env_content/POSTGRES_PASSWORD=/POSTGRES_PASSWORD=${postgres_password}}" > .env
    echo "POSTGRES_PASSWORD diisi dengan nilai acak."
fi

if ! docker info > /dev/null 2>&1; then
    echo "Peringatan: Docker daemon belum aktif. Nyalakan Docker service terlebih dahulu."
    exit 1
fi

echo "Mengunduh image pihak ketiga resmi (PostgreSQL PostGIS, Redis, Mailpit, Caddy)..."
docker compose pull postgres redis mailpit caddy

for repo in backend frontend; do
    if [ -d "$repo/.git" ]; then
        echo "Subdirektori $repo terdeteksi sebagai repositori Git mandiri."
    else
        echo "Catatan: Subdirektori $repo belum terinisialisasi sebagai repositori Git mandiri."
    fi
done

echo ""
echo "Setup workspace lokal berhasil diselesaikan."
echo "Instruksi selanjutnya:"
echo "  1. Jalankan basis data, redis, dan mailpit: docker compose up -d postgres redis mailpit"
echo "  2. Periksa status kontainer:       docker compose ps"
