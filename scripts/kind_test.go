package main

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

func TestDockerEndpoint(t *testing.T) {
	for _, tc := range []struct {
		name, host, context, endpoint, want string
	}{
		{"TCP override", "tcp://127.0.0.1:1", "desktop", "unix:///var/run/docker.sock", "Docker lokal diperlukan"},
		{"SSH context", "", "remote", "ssh://host", "Docker lokal diperlukan"},
		{"invalid context", "", "missing", "", "Gagal memeriksa endpoint Docker"},
		{"Unix override", "unix:///var/run/docker.sock", "remote", "ssh://host", "daemon Docker belum aktif"},
		{"Unix current context", "", "", "unix:///var/run/docker.sock", "daemon Docker belum aktif"},
		{"named pipe context", "", "desktop", "npipe:////./pipe/docker_engine", "daemon Docker belum aktif"},
		{"named pipe backslashes", `npipe://\\.\pipe\docker_engine`, "remote", "ssh://host", "daemon Docker belum aktif"},
		{"named pipe short form", "", "desktop", "npipe://./pipe/docker_engine", "daemon Docker belum aktif"},
		{"remote named pipe context", "", "remote", "npipe:////server/pipe/docker_engine", "Docker lokal diperlukan"},
		{"remote named pipe override", `npipe://\\server\pipe\docker_engine`, "desktop", "npipe:////./pipe/docker_engine", "Docker lokal diperlukan"},
		{"named pipe without name", "npipe:////./pipe/", "", "", "Docker lokal diperlukan"},
	} {
		for _, action := range []string{"up", "down"} {
			t.Run(tc.name+"/"+action, func(t *testing.T) {
				dir := kindTestEnv(t, action)
				t.Setenv("DOCKER_HOST", tc.host)
				t.Setenv("DOCKER_CONTEXT", tc.context)
				t.Setenv("TEST_DOCKER_CONTEXT", tc.context)
				t.Setenv("TEST_DOCKER_ENDPOINT", tc.endpoint)
				t.Setenv("TEST_DOCKER_INFO", filepath.Join(dir, "docker-info"))
				kindTestCommand(t, dir, "docker", `
case "$1" in
context)
    [ -z "$DOCKER_HOST" ] || exit 1
    [ "$DOCKER_CONTEXT" = "$TEST_DOCKER_CONTEXT" ] || exit 1
    [ "$*" = 'context inspect --format {{.Endpoints.docker.Host}}' ] || exit 1
    [ -n "$TEST_DOCKER_ENDPOINT" ] || exit 1
    printf '%s\n' "$TEST_DOCKER_ENDPOINT"
    ;;
info)
    printf '%s\n%s\n' "$DOCKER_HOST" "${DOCKER_CONTEXT+x}" > "$TEST_DOCKER_INFO"
    exit 1
    ;;
*) exit 1 ;;
esac`)
				if err := run(); err == nil || !strings.Contains(err.Error(), tc.want) {
					t.Fatalf("run() = %v, ingin %q", err, tc.want)
				}
				env, err := os.ReadFile(os.Getenv("TEST_DOCKER_INFO"))
				if tc.want == "daemon Docker belum aktif" {
					endpoint := tc.host
					if endpoint == "" {
						endpoint = tc.endpoint
					}
					if err != nil || string(env) != endpoint+"\n\n" {
						t.Fatalf("docker info menerima %q, galat %v; ingin DOCKER_HOST=%q tanpa DOCKER_CONTEXT", env, err, endpoint)
					}
				} else if !os.IsNotExist(err) {
					t.Fatalf("status pemanggilan docker info: %v", err)
				}
			})
		}
	}
}

func TestKubeconfigOwnership(t *testing.T) {
	for _, tc := range []struct {
		name, before, after, want string
		create, delete, keep      bool
	}{
		{name: "missing", delete: true},
		{name: "empty", create: true, delete: true},
		{name: "owned", before: "kind-bridgecare\n", create: true, delete: true},
		{name: "foreign", before: "other\n", want: "konteks selain kind-bridgecare", create: true, keep: true},
		{name: "mixed", before: "kind-bridgecare\nother\n", want: "konteks selain kind-bridgecare", create: true, keep: true},
		{name: "invalid", before: "invalid\n", want: "Gagal membaca konteks kubeconfig", create: true, keep: true},
		{name: "foreign after delete", before: "kind-bridgecare\n", after: "other\n", create: true, delete: true, keep: true},
		{name: "delete fails", before: "kind-bridgecare\n", after: "fail", want: "exit status 1", create: true, delete: true, keep: true},
	} {
		for _, action := range []string{"up", "down"} {
			t.Run(tc.name+"/"+action, func(t *testing.T) {
				dir := kindTestEnv(t, action)
				path := filepath.Join(dir, ".kube", cluster)
				if tc.create {
					if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(path, []byte(tc.before), 0600); err != nil {
						t.Fatal(err)
					}
				}
				t.Setenv("TEST_KUBECONFIG", path)
				t.Setenv("TEST_KUBE_BEFORE", tc.before)
				t.Setenv("TEST_KUBE_AFTER", tc.after)
				t.Setenv("TEST_KIND_DELETE", filepath.Join(dir, "kind-delete"))
				kindTestCommand(t, dir, "docker", `[ "$1" = info ]`)
				kindTestCommand(t, dir, "kubectl", `
[ "$1 $2" = 'version --client' ] && exit 0
[ "$1" = '--kubeconfig' ] && [ "$2" = "$TEST_KUBECONFIG" ] && [ "$3 $4 $5 $6" = 'config get-contexts -o name' ] || exit 1
while IFS= read -r line; do
    [ "$line" != invalid ] || exit 1
    printf '%s\n' "$line"
done < "$2"`)
				kindTestCommand(t, dir, "kind", `
if [ "$1" = version ]; then
    printf 'kind v0.33.0 fixture\n'
    exit 0
fi
[ "$1 $2 $3 $4 $5" = 'delete cluster --name bridgecare --kubeconfig' ] && [ "$6" = "$TEST_KUBECONFIG" ] || exit 2
: > "$TEST_KIND_DELETE"
if [ -n "$TEST_KUBE_BEFORE" ]; then
    IFS= read -r line < "$6" || exit 2
    [ "$line" = kind-bridgecare ] || exit 2
fi
[ "$TEST_KUBE_AFTER" != fail ] || exit 1
[ -f "$6" ] || exit 0
printf '%s' "$TEST_KUBE_AFTER" > "$6"`)
				want, keep, content := tc.want, tc.keep, tc.before
				if action == "up" {
					keep = tc.create
					if tc.delete {
						want = "ENV_FILE tidak bisa dibuka"
					}
				} else if tc.delete && want == "" {
					content = tc.after
				}
				err := run()
				if want == "" && err != nil || want != "" && (err == nil || !strings.Contains(err.Error(), want)) {
					t.Fatalf("run() = %v, ingin %q", err, want)
				}
				_, err = os.Stat(os.Getenv("TEST_KIND_DELETE"))
				if action == "down" && tc.delete && err != nil || (action == "up" || !tc.delete) && !os.IsNotExist(err) {
					t.Fatalf("status pemanggilan kind delete: %v", err)
				}
				data, err := os.ReadFile(path)
				if keep && (err != nil || string(data) != content) || !keep && !os.IsNotExist(err) {
					t.Fatalf("kubeconfig: isi %q, galat %v; ingin dipertahankan=%t dengan isi %q", data, err, keep, content)
				}
			})
		}
	}
}

func kindTestEnv(t *testing.T, action string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("Perintah tiruan memerlukan /bin/sh.")
	}
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	t.Setenv("HOME", dir)
	t.Setenv("ENV_FILE", filepath.Join(dir, "missing.env"))
	t.Setenv("DOCKER_HOST", "unix:///var/run/docker.sock")
	t.Setenv("KIND_EXPERIMENTAL_PROVIDER", "")
	args := os.Args
	os.Args = []string{args[0], action}
	t.Cleanup(func() { os.Args = args })
	kindTestCommand(t, dir, "kind", "exit 1")
	return dir
}

func kindTestCommand(t *testing.T, dir, name, script string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+script+"\n"), 0700); err != nil {
		t.Fatal(err)
	}
}

func TestReadDotenv(t *testing.T) {
	values, err := readDotenv(strings.NewReader("\ufeffexport APP_ENV=test\r\nSMTP_HOST=\r\nSMTP_FROM_NAME=Bridge Care # label\r\nJWT_SIGNING_KEY='a#b $c'\r\nTURN_SECRET=\"with\\tspace\" # label\nMIDTRANS_SERVER_KEY=$(not-a-command)\n"))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"APP_ENV": "test", "SMTP_HOST": "", "SMTP_FROM_NAME": "Bridge Care", "JWT_SIGNING_KEY": "a#b $c",
		"TURN_SECRET": "with\tspace", "MIDTRANS_SERVER_KEY": "$(not-a-command)",
	}
	if !reflect.DeepEqual(values, want) {
		t.Fatal("hasil pembacaan ENV_FILE berbeda")
	}
	if _, err := readDotenv(strings.NewReader("JWT_SIGNING_KEY=\"fixture")); err == nil || strings.Contains(err.Error(), "fixture") {
		t.Fatal("nilai dengan kutip rusak harus ditolak tanpa menyalin nilainya")
	}
}

func TestServiceSecrets(t *testing.T) {
	env := make(map[string]string)
	for _, key := range []string{"POSTGRES_ADMIN_PASSWORD", "JWT_SIGNING_KEY", "PAYMENT_BOOKING_TOKEN", "PAYMENT_CONSULTATION_TOKEN", "PAYMENT_AMBULANCE_TOKEN", "MIDTRANS_SERVER_KEY"} {
		env[key] = "fixture"
	}
	for _, service := range services {
		env[strings.ToUpper(service)+"_DB_PASSWORD"] = service + "-fixture"
	}
	secrets, err := serviceSecrets(env)
	if err != nil {
		t.Fatal(err)
	}
	if len(secrets) != 8 || len(secrets["postgres"]) != 8 || len(secrets["payment"]) != 5 {
		t.Fatal("jumlah rahasia atau kunci per layanan berbeda")
	}
	if !reflect.DeepEqual(secrets["booking"], map[string]string{
		"PAYMENT_BOOKING_TOKEN": "fixture", "DATABASE_URL": "postgres://booking:booking-fixture@postgres:5432/booking?sslmode=disable",
	}) {
		t.Fatal("rahasia booking tidak sesuai dengan konfigurasi layanannya")
	}
	env["PAYMENT_DB_PASSWORD"] = "p@ss"
	if _, err := serviceSecrets(env); err == nil || strings.Contains(err.Error(), "p@ss") {
		t.Fatal("kata sandi database tidak valid harus ditolak tanpa menyalin nilainya")
	}
}

func TestRuntimeConfig(t *testing.T) {
	config := runtimeConfig(map[string]string{"SMTP_HOST": ""}, "127.0.0.1:28498", true)
	if config["CORS_ALLOWED_ORIGINS"] != "http://127.0.0.1:28498,http://localhost:28498" || config["TRUSTED_PROXIES"] != podCIDR || config["SMTP_HOST"] != "" || config["FIREBASE_CREDENTIALS_FILE"] != "/run/bridgecare/firebase/credentials.json" {
		t.Fatal("konfigurasi tidak mempertahankan port aktif, CIDR, atau opsi notification")
	}
}
