package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const cluster = "bridgecare"
const podCIDR = "10.244.0.0/16"
const caddyNodePort = "30488"

var services = []string{"identity", "booking", "consultation", "ambulance", "payment", "reporting", "notification"}
var servicePorts = []string{"28496", "28495", "28494", "28493", "28491", "28490", "28489"}
var postgresPassword = regexp.MustCompile(`^[A-Za-z0-9._~-]+$`)
var dotenvKey = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

type clusterTools struct {
	kind, kubeconfig string
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	if len(os.Args) != 2 || (os.Args[1] != "up" && os.Args[1] != "down") {
		return errors.New("Gunakan up atau down.")
	}
	if err := requireLocalDocker(); err != nil {
		return err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	kind, err := exec.LookPath("kind")
	if err != nil {
		gopath, goErr := exec.Command("go", "env", "GOPATH").Output()
		paths := filepath.SplitList(strings.TrimSpace(string(gopath)))
		if goErr != nil || len(paths) == 0 {
			return errors.New("kind tidak ditemukan di PATH.")
		}
		kind, err = exec.LookPath(filepath.Join(paths[0], "bin", "kind"))
		if err != nil {
			return errors.New("kind tidak ditemukan di PATH atau GOPATH/bin.")
		}
	}
	if err := os.Setenv("KIND_EXPERIMENTAL_PROVIDER", "docker"); err != nil {
		return err
	}
	tools := clusterTools{kind, filepath.Join(home, ".kube", cluster)}
	if err := tools.checkKubeconfig(); err != nil {
		return err
	}
	if err := call(exec.Command("docker", "info", "--format", "{{.ServerVersion}}"), nil); err != nil {
		return errors.New("Docker tidak ditemukan atau daemon Docker belum aktif.")
	}
	version, err := exec.Command(kind, "version").Output()
	if err != nil || !strings.HasPrefix(string(version), "kind v0.33.0 ") {
		return errors.New("Gunakan kind v0.33.0 untuk susunan lokal ini.")
	}
	if os.Args[1] == "down" {
		return tools.down()
	}
	if err := call(exec.Command("kubectl", "version", "--client"), nil); err != nil {
		return errors.New("kubectl tidak ditemukan atau tidak bisa dijalankan.")
	}
	return tools.up()
}

func requireLocalDocker() error {
	endpoint := os.Getenv("DOCKER_HOST")
	if endpoint == "" {
		output, err := exec.Command("docker", "context", "inspect", "--format", "{{.Endpoints.docker.Host}}").Output()
		if err != nil {
			return fmt.Errorf("Gagal memeriksa endpoint Docker: %w", err)
		}
		endpoint = strings.TrimSpace(string(output))
	}
	scheme, address, _ := strings.Cut(endpoint, "://")
	pipe, localPipe := strings.CutPrefix(strings.TrimLeft(strings.ReplaceAll(address, `\`, "/"), "/"), "./pipe/")
	localUnix := scheme == "unix" && address != ""
	localNpipe := scheme == "npipe" && localPipe && pipe != ""
	if !localUnix && !localNpipe {
		return errors.New("Docker lokal diperlukan: gunakan unix:// atau named pipe lokal (npipe:////./pipe/...).")
	}
	if err := os.Setenv("DOCKER_HOST", endpoint); err != nil {
		return err
	}
	return os.Unsetenv("DOCKER_CONTEXT")
}

func (tools clusterTools) down() error {
	if err := call(exec.Command(tools.kind, "delete", "cluster", "--name", cluster, "--kubeconfig", tools.kubeconfig), nil); err != nil {
		return err
	}
	contexts, err := tools.kubeconfigContexts()
	if err != nil || contexts != "" {
		return err
	}
	if err := os.Remove(tools.kubeconfig); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func (tools clusterTools) up() error {
	path := os.Getenv("ENV_FILE")
	if path == "" {
		path = ".env"
	}
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("ENV_FILE tidak bisa dibuka: %w", err)
	}
	env, err := readDotenv(file)
	file.Close()
	if err != nil {
		return err
	}
	secrets, err := serviceSecrets(env)
	if err != nil {
		return err
	}
	firebase, err := firebaseCredentials(env["FIREBASE_CREDENTIALS_FILE"])
	if err != nil {
		return err
	}
	root, err := os.Getwd()
	if err != nil {
		return err
	}
	compose, err := exec.Command("docker", "ps", "--quiet", "--filter", "label=com.docker.compose.project.working_dir="+root).Output()
	if err != nil {
		return errors.New("Gagal memeriksa kontainer Compose.")
	}
	if len(bytes.TrimSpace(compose)) > 0 {
		fmt.Fprintln(os.Stderr, "Peringatan: Compose masih menyala. Port dan data kind terpisah dari Compose.")
	}
	address, err := tools.ensureCluster()
	if err != nil {
		return err
	}
	if err := tools.checkDatabasePasswords(secrets["postgres"]); err != nil {
		return err
	}
	tag := time.Now().UTC().Format("20060102-150405.000000000")
	if err := tools.buildImages(env, tag); err != nil {
		return err
	}
	if err := tools.applyConfiguration(env, secrets, firebase, address); err != nil {
		return err
	}
	rendered, err := tools.kubectl("kustomize", "deploy/k8s/overlays/local").Output()
	if err != nil {
		return fmt.Errorf("Kustomize gagal: %w", err)
	}
	for _, name := range append(append([]string{}, services...), "frontend") {
		rendered = bytes.ReplaceAll(rendered, []byte("bridgecare-"+name+":local"), []byte("bridgecare-"+name+":"+tag))
	}
	if err := call(tools.kubectl("apply", "--server-side", "--field-manager=bridgecare-kind", "-f", "-"), bytes.NewReader(rendered)); err != nil {
		return err
	}
	if err := call(tools.kubectl("rollout", "restart", "deployment/caddy"), nil); err != nil {
		return err
	}
	for _, name := range []string{"statefulset/postgres", "statefulset/redis", "statefulset/nats", "deployment/identity", "deployment/payment", "deployment/booking", "deployment/consultation", "deployment/ambulance", "deployment/reporting", "deployment/notification", "deployment/frontend", "deployment/jaeger", "deployment/mailpit", "deployment/caddy"} {
		if err := call(tools.kubectl("rollout", "status", name, "--timeout=8m"), nil); err != nil {
			return fmt.Errorf("Rollout %s gagal: %w", name, err)
		}
	}
	fmt.Printf("Bridge Care: http://%s\nKubeconfig: %s\n", address, tools.kubeconfig)
	return nil
}

func (tools clusterTools) ensureCluster() (string, error) {
	listed, err := exec.Command(tools.kind, "get", "clusters").Output()
	if err != nil {
		return "", errors.New("Gagal memeriksa daftar klaster kind.")
	}
	found := false
	for _, name := range strings.Fields(string(listed)) {
		found = found || name == cluster
	}
	if !found {
		api, web, err := localPorts()
		if err != nil {
			return "", err
		}
		cfg := fmt.Sprintf(`kind: Cluster
apiVersion: kind.x-k8s.io/v1alpha4
networking:
  apiServerAddress: 127.0.0.1
  apiServerPort: %d
  podSubnet: %s
nodes:
  - role: control-plane
    extraPortMappings:
      - containerPort: %s
        hostPort: %d
        listenAddress: 127.0.0.1
`, api, podCIDR, caddyNodePort, web)
		if err := tools.checkKubeconfig(); err != nil {
			return "", err
		}
		if err := os.MkdirAll(filepath.Dir(tools.kubeconfig), 0700); err != nil {
			return "", err
		}
		if err := call(exec.Command(tools.kind, "create", "cluster", "--name", cluster, "--kubeconfig", tools.kubeconfig, "--wait", "5m", "--config", "-"), strings.NewReader(cfg)); err != nil {
			return "", err
		}
	}
	binding, err := exec.Command("docker", "port", cluster+"-control-plane", caddyNodePort+"/tcp").Output()
	if err != nil {
		return "", errors.New("Klaster bridgecare tidak memiliki pemetaan NodePort Caddy yang diperlukan.")
	}
	address := strings.TrimSpace(string(binding))
	host, port, err := net.SplitHostPort(address)
	if err != nil || host != "127.0.0.1" || (port != "28488" && port != "28498" && port != "28499") {
		return "", errors.New("Klaster bridgecare tidak memakai port loopback Caddy dalam blok Bridge Care.")
	}
	config, err := exec.Command(tools.kind, "get", "kubeconfig", "--name", cluster).Output()
	if err != nil {
		return "", errors.New("Gagal membaca kubeconfig khusus bridgecare.")
	}
	if err := tools.writeKubeconfig(config); err != nil {
		return "", err
	}
	cidrs, err := tools.kubectl("get", "nodes", "-o", "jsonpath={.items[*].spec.podCIDR}").Output()
	prefix, parseErr := netip.ParsePrefix(strings.TrimSpace(string(cidrs)))
	if err != nil || parseErr != nil || prefix.Bits() < 16 || !netip.MustParsePrefix(podCIDR).Contains(prefix.Addr()) {
		return "", errors.New("CIDR pod tidak cocok dengan konfigurasi proxy klaster satu node Bridge Care.")
	}
	for attempt := 0; attempt < 30; attempt++ {
		node := cluster + "-control-plane"
		if exec.Command("docker", "exec", node, "nft", "list", "table", "inet", "kindnet-network-policies").Run() == nil {
			queues, err := exec.Command("docker", "exec", node, "cat", "/proc/net/netfilter/nfnetlink_queue").Output()
			for _, line := range strings.Split(string(queues), "\n") {
				if fields := strings.Fields(line); err == nil && len(fields) > 0 && fields[0] == "101" {
					return address, nil
				}
			}
		}
		time.Sleep(time.Second)
	}
	return "", errors.New("NetworkPolicy kindnet belum aktif. Periksa dukungan nftables dan nfnetlink_queue pada kernel Docker.")
}

func localPorts() (int, int, error) {
	reserve := func(candidates ...int) (net.Listener, int) {
		for _, port := range candidates {
			listener, err := net.Listen("tcp4", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
			if err == nil {
				return listener, port
			}
		}
		return nil, 0
	}
	web, webPort := reserve(28488, 28498, 28499)
	if web == nil {
		return 0, 0, errors.New("Tidak ada port loopback Caddy yang bebas di antara 28488, 28498, dan 28499.")
	}
	defer web.Close()
	api, apiPort := reserve(28497, 28498, 28499)
	if api == nil {
		return 0, 0, errors.New("Tidak ada port loopback API Kubernetes yang bebas di antara 28497, 28498, dan 28499.")
	}
	api.Close()
	return apiPort, webPort, nil
}

func (tools clusterTools) kubeconfigContexts() (string, error) {
	info, err := os.Lstat(tools.kubeconfig)
	if os.IsNotExist(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("Kubeconfig %s bukan berkas biasa.", tools.kubeconfig)
	}
	if info.Size() == 0 {
		return "", nil
	}
	output, err := exec.Command("kubectl", "--kubeconfig", tools.kubeconfig, "config", "get-contexts", "-o", "name").Output()
	if err != nil {
		return "", fmt.Errorf("Gagal membaca konteks kubeconfig %s: %w", tools.kubeconfig, err)
	}
	return strings.TrimSuffix(string(output), "\n"), nil
}

func (tools clusterTools) checkKubeconfig() error {
	contexts, err := tools.kubeconfigContexts()
	if err != nil {
		return err
	}
	if contexts != "" && contexts != "kind-"+cluster {
		return fmt.Errorf("Kubeconfig %s berisi konteks selain kind-%s; operasi dibatalkan.", tools.kubeconfig, cluster)
	}
	return nil
}

func (tools clusterTools) writeKubeconfig(content []byte) error {
	if err := tools.checkKubeconfig(); err != nil {
		return err
	}
	dir := filepath.Dir(tools.kubeconfig)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".bridgecare-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, writeErr := file.Write(content)
	closeErr := file.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
		return err
	}
	return os.Rename(file.Name(), tools.kubeconfig)
}

func (tools clusterTools) kubectl(args ...string) *exec.Cmd {
	return exec.Command("kubectl", append([]string{"--kubeconfig", tools.kubeconfig, "--context", "kind-bridgecare", "--namespace", cluster}, args...)...)
}

func call(cmd *exec.Cmd, input io.Reader) error {
	cmd.Stdin = input
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func (tools clusterTools) buildImages(env map[string]string, tag string) error {
	for index, name := range services {
		image := "bridgecare-" + name + ":" + tag
		if err := call(exec.Command("docker", "build", "--target", "service", "--build-arg", "SERVICE="+name, "--build-arg", "SERVICE_HTTP_PORT="+servicePorts[index], "-t", image, "backend"), nil); err != nil {
			return fmt.Errorf("Build %s gagal: %w", name, err)
		}
		if err := call(exec.Command(tools.kind, "load", "docker-image", "--name", cluster, image), nil); err != nil {
			return fmt.Errorf("Pemuatan %s gagal: %w", name, err)
		}
	}
	image := "bridgecare-frontend:" + tag
	frontend := exec.Command("docker", "build", "--target", "production", "--build-arg", "VITE_API_URL", "--build-arg", "VITE_MIDTRANS_CLIENT_KEY", "--build-arg", "VITE_MIDTRANS_SNAP_URL", "-t", image, "frontend")
	frontend.Env = append(os.Environ(), "VITE_API_URL=/api", "VITE_MIDTRANS_CLIENT_KEY="+env["MIDTRANS_CLIENT_KEY"], "VITE_MIDTRANS_SNAP_URL="+env["MIDTRANS_SNAP_URL"])
	if err := call(frontend, nil); err != nil {
		return fmt.Errorf("Build frontend gagal: %w", err)
	}
	return call(exec.Command(tools.kind, "load", "docker-image", "--name", cluster, image), nil)
}

func serviceSecrets(env map[string]string) (map[string]map[string]string, error) {
	postgres := map[string]string{"POSTGRES_PASSWORD": env["POSTGRES_ADMIN_PASSWORD"]}
	if postgres["POSTGRES_PASSWORD"] == "" {
		return nil, errors.New("POSTGRES_ADMIN_PASSWORD wajib diisi.")
	}
	for _, key := range []string{"JWT_SIGNING_KEY", "PAYMENT_BOOKING_TOKEN", "PAYMENT_CONSULTATION_TOKEN", "PAYMENT_AMBULANCE_TOKEN", "MIDTRANS_SERVER_KEY"} {
		if env[key] == "" {
			return nil, fmt.Errorf("%s wajib diisi.", key)
		}
	}
	specific := map[string][]string{
		"identity":     {"JWT_SIGNING_KEY"},
		"booking":      {"PAYMENT_BOOKING_TOKEN"},
		"consultation": {"PAYMENT_CONSULTATION_TOKEN", "TURN_SECRET"},
		"ambulance":    {"PAYMENT_AMBULANCE_TOKEN"},
		"payment":      {"PAYMENT_BOOKING_TOKEN", "PAYMENT_CONSULTATION_TOKEN", "PAYMENT_AMBULANCE_TOKEN", "MIDTRANS_SERVER_KEY"},
		"notification": {"SMTP_USER", "SMTP_PASSWORD"},
	}
	secrets := map[string]map[string]string{"postgres": postgres}
	for _, service := range services {
		key := strings.ToUpper(service) + "_DB_PASSWORD"
		if !postgresPassword.MatchString(env[key]) {
			return nil, fmt.Errorf("%s wajib diisi dengan karakter A-Z, a-z, 0-9, titik, garis bawah, tanda hubung, atau tilde.", key)
		}
		postgres[key] = env[key]
		secrets[service] = map[string]string{"DATABASE_URL": fmt.Sprintf("postgres://%s:%s@postgres:5432/%s?sslmode=disable", service, env[key], service)}
		for _, key := range specific[service] {
			secrets[service][key] = env[key]
		}
	}
	return secrets, nil
}

func readDotenv(input io.Reader) (map[string]string, error) {
	env := make(map[string]string)
	scan := bufio.NewScanner(input)
	for line := 1; scan.Scan(); line++ {
		text := strings.TrimSpace(strings.TrimPrefix(scan.Text(), "\uFEFF"))
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		key, value, ok := strings.Cut(strings.TrimPrefix(text, "export "), "=")
		key = strings.TrimSpace(key)
		if !ok || !dotenvKey.MatchString(key) {
			return nil, fmt.Errorf("Format ENV_FILE tidak valid pada baris %d.", line)
		}
		value = strings.TrimSpace(value)
		if strings.HasPrefix(value, `"`) || strings.HasPrefix(value, "'") {
			quote := value[0]
			index := 1
			for index < len(value) && value[index] != quote {
				if quote == '"' && value[index] == '\\' {
					index++
				}
				index++
			}
			if index >= len(value) || (strings.TrimSpace(value[index+1:]) != "" && !strings.HasPrefix(strings.TrimSpace(value[index+1:]), "#")) {
				return nil, fmt.Errorf("Tanda kutip ENV_FILE tidak valid pada baris %d.", line)
			}
			if quote == '"' {
				var err error
				value, err = strconv.Unquote(value[:index+1])
				if err != nil {
					return nil, fmt.Errorf("Escape ENV_FILE tidak valid pada baris %d.", line)
				}
			} else {
				value = value[1:index]
			}
		} else {
			for index := 1; index < len(value); index++ {
				if value[index] == '#' && (value[index-1] == ' ' || value[index-1] == '\t') {
					value = strings.TrimSpace(value[:index])
					break
				}
			}
		}
		if strings.ContainsRune(value, 0) {
			return nil, fmt.Errorf("Nilai ENV_FILE tidak valid pada baris %d.", line)
		}
		env[key] = value
	}
	return env, scan.Err()
}

func firebaseCredentials(path string) ([]byte, error) {
	if path == "" {
		return nil, nil
	}
	data, err := os.ReadFile(path)
	if err != nil || !json.Valid(data) {
		return nil, errors.New("FIREBASE_CREDENTIALS_FILE harus menunjuk berkas JSON yang dapat dibaca.")
	}
	return data, nil
}

func runtimeConfig(env map[string]string, address string, firebase bool) map[string]string {
	defaults := map[string]string{
		"APP_ENV": "development", "JWT_EXPIRY_MINUTES": "15", "REFRESH_TOKEN_EXPIRY_DAYS": "7", "COOKIE_SECURE": "", "SWAGGER_ENABLED": "",
		"MIDTRANS_IS_PRODUCTION": "false", "TURN_URLS": "", "TURN_TTL_SECONDS": "3600", "SMTP_PORT": "1025",
		"SMTP_FROM_EMAIL": "noreply@bridgecare.local", "SMTP_FROM_NAME": "Bridge Care",
	}
	for key := range defaults {
		if env[key] != "" {
			defaults[key] = env[key]
		}
	}
	defaults["SMTP_HOST"] = "mailpit"
	if host, exists := env["SMTP_HOST"]; exists {
		defaults["SMTP_HOST"] = host
	}
	_, port, _ := net.SplitHostPort(address)
	defaults["CORS_ALLOWED_ORIGINS"] = fmt.Sprintf("http://%s,http://localhost:%s", address, port)
	defaults["TRUSTED_PROXIES"] = podCIDR
	defaults["FIREBASE_CREDENTIALS_FILE"] = ""
	if firebase {
		defaults["FIREBASE_CREDENTIALS_FILE"] = "/run/bridgecare/firebase/credentials.json"
	}
	return defaults
}

func (tools clusterTools) checkDatabasePasswords(expected map[string]string) error {
	pvc, err := tools.kubectl("get", "pvc", "data-postgres-0", "--ignore-not-found", "-o", "name").Output()
	if err != nil {
		ns, nsErr := tools.kubectl("get", "namespace", cluster, "--ignore-not-found", "-o", "name").Output()
		if nsErr == nil && len(bytes.TrimSpace(ns)) == 0 {
			return nil
		}
		return errors.New("Gagal memeriksa PVC PostgreSQL.")
	}
	if len(bytes.TrimSpace(pvc)) == 0 {
		return nil
	}
	stored, err := tools.kubectl("get", "secret", "postgres", "-o", "json").Output()
	var current struct{ Data map[string][]byte }
	if err != nil || json.Unmarshal(stored, &current) != nil {
		return errors.New("PVC PostgreSQL sudah ada, tetapi rahasia asal tidak dapat dibaca.")
	}
	value := make(map[string]string, len(current.Data))
	for key, data := range current.Data {
		value[key] = string(data)
	}
	if !reflect.DeepEqual(value, expected) {
		return errors.New("Kata sandi PostgreSQL berbeda dari inisialisasi PVC. Skrip ini tidak merotasi kata sandi database.")
	}
	return nil
}

func (tools clusterTools) applyConfiguration(env map[string]string, secrets map[string]map[string]string, firebase []byte, address string) error {
	if err := call(tools.kubectl("apply", "--server-side", "--field-manager=bridgecare-kind", "-f", "deploy/k8s/overlays/local/namespace.yaml"), nil); err != nil {
		return err
	}
	for _, name := range append(append([]string{}, services...), "postgres") {
		data := make(map[string][]byte, len(secrets[name]))
		for key, value := range secrets[name] {
			data[key] = []byte(value)
		}
		if err := tools.applyObject("Secret", name, data, true); err != nil {
			return err
		}
	}
	if firebase != nil {
		if err := tools.applyObject("Secret", "notification-firebase", map[string][]byte{"credentials.json": firebase}, true); err != nil {
			return err
		}
	} else if err := call(tools.kubectl("delete", "secret", "notification-firebase", "--ignore-not-found"), nil); err != nil {
		return err
	}
	if err := tools.applyObject("ConfigMap", "bridgecare-runtime", runtimeConfig(env, address, firebase != nil), false); err != nil {
		return err
	}
	for _, source := range []struct{ name, key, path string }{
		{"caddyfile", "Caddyfile", "caddy/Caddyfile"},
		{"init-databases", "20-bridgecare.sql", "scripts/init-databases.sql"},
	} {
		data, err := os.ReadFile(source.path)
		if err != nil {
			return err
		}
		if err := tools.applyObject("ConfigMap", source.name, map[string]string{source.key: string(data)}, false); err != nil {
			return err
		}
	}
	return nil
}

func (tools clusterTools) applyObject(kind, name string, data any, confidential bool) error {
	object, err := json.Marshal(map[string]any{
		"apiVersion": "v1", "kind": kind, "metadata": map[string]string{"name": name, "namespace": cluster}, "data": data,
	})
	if err != nil {
		return err
	}
	cmd := tools.kubectl("apply", "--server-side", "--field-manager=bridgecare-kind", "-f", "-")
	if !confidential {
		return call(cmd, bytes.NewReader(object))
	}
	cmd.Stdin = bytes.NewReader(object)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("Gagal menerapkan rahasia %s: %w", name, err)
	}
	return nil
}
